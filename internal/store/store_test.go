package store

import (
	"bytes"
	"fmt"
	"runtime"
	"sync"
	"testing"
	"time"
)

func allStores() []struct {
	name string
	new  func() Store
} {
	return []struct {
		name string
		new  func() Store
	}{
		{name: "ShardedStore", new: func() Store { return NewShardedStore() }},
	}
}

func TestStoreCRUDAndMultiKeys(t *testing.T) {
	for _, impl := range allStores() {
		t.Run(impl.name, func(t *testing.T) {
			s := impl.new()

			if val, ok := s.Get("missing"); ok || val != nil {
				t.Fatalf("Get(missing) = (%v, %v), want (nil, false)", val, ok)
			}

			s.Set("a", []byte("hello"))
			s.Set("empty", []byte{})
			s.Set("bin", []byte("x\r\ny\x00z"))

			if val, ok := s.Get("a"); !ok || !bytes.Equal(val, []byte("hello")) {
				t.Fatalf("Get(a) = (%q, %v), want (\"hello\", true)", val, ok)
			}
			if val, ok := s.Get("empty"); !ok || len(val) != 0 {
				t.Fatalf("Get(empty) = (%v, %v), want ([], true)", val, ok)
			}
			if val, ok := s.Get("bin"); !ok || !bytes.Equal(val, []byte("x\r\ny\x00z")) {
				t.Fatalf("Get(bin) = (%q, %v), want binary payload", val, ok)
			}

			// Overwrite existing key.
			s.Set("a", []byte("world"))
			if val, ok := s.Get("a"); !ok || !bytes.Equal(val, []byte("world")) {
				t.Fatalf("Get(a) after overwrite = (%q, %v), want (\"world\", true)", val, ok)
			}

			// Exists counts duplicates for existing keys (matching real Redis).
			if got := s.Exists([]string{"a", "a", "empty", "missing"}); got != 3 {
				t.Fatalf("Exists = %d, want 3", got)
			}

			// Del deletes each existing key once even if repeated in input.
			if got := s.Del([]string{"a", "a", "missing", "empty"}); got != 2 {
				t.Fatalf("Del = %d, want 2", got)
			}
			if got := s.Del([]string{"a"}); got != 0 {
				t.Fatalf("second Del(a) = %d, want 0", got)
			}
			if got := s.Exists([]string{"a", "empty", "bin"}); got != 1 {
				t.Fatalf("Exists after Del = %d, want 1", got)
			}
			if _, ok := s.Get("a"); ok {
				t.Fatalf("Get(a) after Del returned ok=true, want false")
			}
		})
	}
}

func TestStoreByteSliceIsolation(t *testing.T) {
	for _, impl := range allStores() {
		t.Run(impl.name, func(t *testing.T) {
			s := impl.new()

			in := []byte("original")
			s.Set("k", in)
			// Mutating caller's input slice must not corrupt stored data.
			in[0] = 'X'

			got1, ok := s.Get("k")
			if !ok || !bytes.Equal(got1, []byte("original")) {
				t.Fatalf("stored value corrupted by input mutation: %q", got1)
			}

			// Mutating returned slice must not corrupt stored data.
			got1[0] = 'Y'
			got2, ok := s.Get("k")
			if !ok || !bytes.Equal(got2, []byte("original")) {
				t.Fatalf("stored value corrupted by output mutation: %q", got2)
			}
		})
	}
}

func TestStoreConcurrentAccess(t *testing.T) {
	for _, impl := range allStores() {
		t.Run(impl.name, func(t *testing.T) {
			s := impl.new()
			const workers = 16
			const ops = 300

			var wg sync.WaitGroup
			wg.Add(workers)
			for w := range workers {
				go func(id int) {
					defer wg.Done()
					for i := range ops {
						k := fmt.Sprintf("key:%06d", (id*37+i)%256)
						val := []byte(fmt.Sprintf("v-%d-%d", id, i))
						s.Set(k, val)
						val[0] = '!'
						if got, ok := s.Get(k); ok && len(got) > 0 {
							got[0] = 'Z' // Ensure concurrent output mutation does not race.
						}
						_ = s.Exists([]string{k, "key:000000", "key:000099"})
						if i%5 == 0 {
							_ = s.Del([]string{k, "key:000001"})
						}
					}
				}(w)
			}
			wg.Wait()
		})
	}
}

func TestShardedStoreDistribution(t *testing.T) {
	s := NewShardedStore()
	const totalKeys = 10000
	for i := 0; i < totalKeys; i++ {
		s.Set(fmt.Sprintf("key:%012d", i), []byte("v"))
	}

	nonEmpty := 0
	minCount, maxCount := totalKeys, 0
	for i := range s.shards {
		n := len(s.shards[i].entry)
		if n > 0 {
			nonEmpty++
		}
		if n < minCount {
			minCount = n
		}
		if n > maxCount {
			maxCount = n
		}
	}

	if nonEmpty != shardNum {
		t.Fatalf("non-empty shards = %d, want %d", nonEmpty, shardNum)
	}
	// Ideal average is ~156 keys/shard; reject heavily skewed hashing.
	if minCount < 80 || maxCount > 260 {
		t.Fatalf("skewed shard distribution: min=%d, max=%d (avg=%.1f)", minCount, maxCount, float64(totalKeys)/float64(shardNum))
	}
}

func TestStoreTTLAndLazyExpiration(t *testing.T) {
	s := NewShardedStore()

	// 1. Missing key semantics.
	if got := s.PTTL("missing"); got != -2 {
		t.Fatalf("PTTL(missing) = %d, want -2", got)
	}
	if s.Expire("missing", time.Second) {
		t.Fatalf("Expire(missing) = true, want false")
	}
	if s.Expire("missing", 0) {
		t.Fatalf("Expire(missing, 0) = true, want false")
	}
	if s.Persist("missing") {
		t.Fatalf("Persist(missing) = true, want false")
	}

	// 2. Permanent key semantics.
	s.Set("perm", []byte("v"))
	if got := s.PTTL("perm"); got != -1 {
		t.Fatalf("PTTL(perm) = %d, want -1", got)
	}
	if s.Persist("perm") {
		t.Fatalf("Persist(perm) = true, want false (already has no TTL)")
	}

	// 3. SetWithTTL + overwrite with Set clears TTL.
	s.SetWithTTL("over", []byte("v1"), 5*time.Second)
	if pttl := s.PTTL("over"); pttl <= 0 || pttl > 5000 {
		t.Fatalf("PTTL(over) = %d, want in (0, 5000]", pttl)
	}
	s.Set("over", []byte("v2"))
	if pttl := s.PTTL("over"); pttl != -1 {
		t.Fatalf("PTTL(over) after Set overwrite = %d, want -1", pttl)
	}

	// 4. Expire + Persist lifecycle.
	if !s.Expire("perm", 80*time.Millisecond) {
		t.Fatalf("Expire(perm) = false, want true")
	}
	if pttl := s.PTTL("perm"); pttl <= 0 || pttl > 80 {
		t.Fatalf("PTTL(perm) after Expire = %d, want in (0, 80]", pttl)
	}
	if !s.Persist("perm") {
		t.Fatalf("Persist(perm) = false, want true")
	}
	if s.Persist("perm") {
		t.Fatalf("second Persist(perm) = true, want false")
	}
	if pttl := s.PTTL("perm"); pttl != -1 {
		t.Fatalf("PTTL(perm) after Persist = %d, want -1", pttl)
	}

	// 5. Expire with ttl <= 0 immediately deletes existing key and returns true.
	s.Set("z0", []byte("1"))
	if !s.Expire("z0", 0) {
		t.Fatalf("Expire(z0, 0) = false, want true")
	}
	if _, ok := s.Get("z0"); ok {
		t.Fatalf("Get(z0) after Expire(0) = ok, want false")
	}
	s.Set("zneg", []byte("1"))
	if !s.Expire("zneg", -5*time.Second) {
		t.Fatalf("Expire(zneg, -5s) = false, want true")
	}
	if s.PTTL("zneg") != -2 {
		t.Fatalf("PTTL(zneg) after Expire(-5s) != -2")
	}

	// 6. Lazy expiration across every entry point (Get, Exists, Del, PTTL, Expire, Persist).
	keys := []string{"exp_get", "exp_exists", "exp_del", "exp_pttl", "exp_expire", "exp_persist"}
	for _, k := range keys {
		s.SetWithTTL(k, []byte("short"), 35*time.Millisecond)
	}
	time.Sleep(60 * time.Millisecond)

	if val, ok := s.Get("exp_get"); ok || val != nil {
		t.Fatalf("Get(expired) = (%q, %v), want (nil, false)", val, ok)
	}
	if n := s.Exists([]string{"exp_exists", "perm"}); n != 1 {
		t.Fatalf("Exists(expired, perm) = %d, want 1", n)
	}
	if n := s.Del([]string{"exp_del"}); n != 0 {
		t.Fatalf("Del(expired) = %d, want 0", n)
	}
	if pttl := s.PTTL("exp_pttl"); pttl != -2 {
		t.Fatalf("PTTL(expired) = %d, want -2", pttl)
	}
	if s.Expire("exp_expire", time.Second) {
		t.Fatalf("Expire(expired) = true, want false")
	}
	if s.Persist("exp_persist") {
		t.Fatalf("Persist(expired) = true, want false")
	}

	// Confirm lazy deletion actually removed the expired entries from shard maps.
	for _, k := range keys {
		sh := &s.shards[hashStringToShard(k)]
		sh.mu.RLock()
		_, stillPresent := sh.entry[k]
		sh.mu.RUnlock()
		if stillPresent {
			t.Fatalf("expired key %q was not lazily deleted from shard map", k)
		}
	}
}

func TestStoreTTLConcurrentAccess(t *testing.T) {
	s := NewShardedStore()
	const workers = 16
	const ops = 400

	var wg sync.WaitGroup
	wg.Add(workers)
	for w := range workers {
		go func(id int) {
			defer wg.Done()
			for i := range ops {
				k := fmt.Sprintf("hot:%d", (id*7+i)%16)
				val := []byte(fmt.Sprintf("v-%d-%d", id, i))
				switch i % 8 {
				case 0:
					s.Set(k, val)
				case 1:
					s.SetWithTTL(k, val, time.Duration((i%5)+1)*time.Millisecond)
				case 2:
					if got, ok := s.Get(k); ok && len(got) > 0 {
						got[0] = 'X'
					}
				case 3:
					_ = s.Exists([]string{k, "hot:0"})
				case 4:
					if pttl := s.PTTL(k); pttl < -2 {
						t.Errorf("PTTL(%q) returned invalid negative value %d", k, pttl)
						return
					}
				case 5:
					_ = s.Expire(k, time.Duration((i%4)-1)*time.Millisecond)
				case 6:
					_ = s.Persist(k)
				case 7:
					_ = s.Del([]string{k})
				}
			}
		}(w)
	}
	wg.Wait()
}

func TestStoreActiveExpireAndZeroLeak(t *testing.T) {
	// Let any prior test goroutines settle before recording baseline.
	runtime.GC()
	time.Sleep(10 * time.Millisecond)
	baseG := runtime.NumGoroutine()

	s := NewShardedStore()
	// Calling StartActiveExpire twice must only launch one background goroutine.
	s.StartActiveExpire(10 * time.Millisecond)
	s.StartActiveExpire(10 * time.Millisecond)

	// Populate 3000 short-TTL keys across all 64 shards (including shard 63 with >16 rounds)
	// plus permanent, overwritten, and persisted keys.
	const expiringCount = 3000
	for i := 0; i < expiringCount; i++ {
		s.SetWithTTL(fmt.Sprintf("exp:%d", i), []byte("v"), 25*time.Millisecond)
	}
	for i := 0; i < 20; i++ {
		s.Set(fmt.Sprintf("perm:%d", i), []byte("keep"))
		kOver := fmt.Sprintf("over:%d", i)
		s.SetWithTTL(kOver, []byte("tmp"), 25*time.Millisecond)
		s.Set(kOver, []byte("keep"))
		kPers := fmt.Sprintf("pers:%d", i)
		s.SetWithTTL(kPers, []byte("tmp"), 25*time.Millisecond)
		s.Persist(kPers)
	}

	// Never call Get/Exists on expiring keys; wait for background active expiration to clean them.
	deadline := time.Now().Add(2 * time.Second)
	for {
		totalEntries := 0
		totalExpires := 0
		for i := range s.shards {
			s.shards[i].mu.RLock()
			totalEntries += len(s.shards[i].entry)
			totalExpires += len(s.shards[i].expires)
			s.shards[i].mu.RUnlock()
		}
		if totalEntries == 60 && totalExpires == 0 {
			break
		}
		if time.Now().After(deadline) {
			s.Close()
			t.Fatalf("active expire did not clean up in time: entries=%d (want 60), expires=%d (want 0)", totalEntries, totalExpires)
		}
		time.Sleep(15 * time.Millisecond)
	}

	// Verify surviving permanent/overwritten/persisted keys are intact.
	for i := 0; i < 20; i++ {
		for _, prefix := range []string{"perm:", "over:", "pers:"} {
			if val, ok := s.Get(fmt.Sprintf("%s%d", prefix, i)); !ok || string(val) != "keep" && string(val) != "tmp" {
				s.Close()
				t.Fatalf("surviving key %s%d lost or corrupted: (%q, %v)", prefix, i, val, ok)
			}
		}
	}

	// Close must be idempotent and leave zero leaked goroutines.
	s.Close()
	s.Close()

	// Also verify Close on an unstarted store is safe.
	unstarted := NewShardedStore()
	unstarted.Close()

	time.Sleep(20 * time.Millisecond)
	afterG := runtime.NumGoroutine()
	if afterG > baseG {
		t.Fatalf("goroutine leak detected: before=%d, after=%d", baseG, afterG)
	}
}

func TestStoreActiveExpireConcurrentStress(t *testing.T) {
	s := NewShardedStore()
	s.StartActiveExpire(2 * time.Millisecond)
	defer s.Close()

	// Seed shard 63 heavily so activeExpireLoop exercises >16 rounds on the last shard (wraparound check).
	seededShard63 := 0
	for i := 0; seededShard63 < 400; i++ {
		k := fmt.Sprintf("s63:%d", i)
		if hashStringToShard(k) == shardNum-1 {
			s.SetWithTTL(k, []byte("x"), 5*time.Millisecond)
			seededShard63++
		}
	}

	const workers = 12
	const ops = 300
	var wg sync.WaitGroup
	wg.Add(workers)
	for w := range workers {
		go func(id int) {
			defer wg.Done()
			for i := range ops {
				k := fmt.Sprintf("mix:%d", (id*13+i)%64)
				switch i % 6 {
				case 0:
					s.SetWithTTL(k, []byte("v"), time.Duration((i%4)+1)*time.Millisecond)
				case 1:
					s.Set(k, []byte("p"))
				case 2:
					_ = s.Del([]string{k})
				case 3:
					_, _ = s.Get(k)
				case 4:
					_ = s.Expire(k, 2*time.Millisecond)
				case 5:
					_ = s.Persist(k)
				}
			}
		}(w)
	}
	wg.Wait()
	// Give the active loop a couple ticks to finish sweeping shard 63.
	time.Sleep(40 * time.Millisecond)
}

func BenchmarkStoreParallelSet(b *testing.B) {
	keys := make([]string, 10000)
	for i := range keys {
		keys[i] = fmt.Sprintf("key:%012d", i)
	}
	val := bytes.Repeat([]byte("a"), 64)

	for _, impl := range allStores() {
		b.Run(impl.name, func(b *testing.B) {
			s := impl.new()
			b.ResetTimer()
			b.RunParallel(func(pb *testing.PB) {
				i := 0
				for pb.Next() {
					s.Set(keys[i%len(keys)], val)
					i++
				}
			})
		})
	}
}

func BenchmarkStoreParallelGet(b *testing.B) {
	keys := make([]string, 10000)
	val := bytes.Repeat([]byte("a"), 64)
	for i := range keys {
		keys[i] = fmt.Sprintf("key:%012d", i)
	}

	for _, impl := range allStores() {
		b.Run(impl.name, func(b *testing.B) {
			s := impl.new()
			for _, k := range keys {
				s.Set(k, val)
			}
			b.ResetTimer()
			b.RunParallel(func(pb *testing.PB) {
				i := 0
				for pb.Next() {
					_, _ = s.Get(keys[i%len(keys)])
					i++
				}
			})
		})
	}
}
