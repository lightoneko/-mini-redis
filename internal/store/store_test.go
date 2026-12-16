package store

import (
	"bytes"
	"fmt"
	"sync"
	"testing"
)

func TestStoreCRUDAndMultiKeys(t *testing.T) {
	s := NewSingleMapStore()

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
}

func TestStoreByteSliceIsolation(t *testing.T) {
	s := NewSingleMapStore()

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
}

func TestStoreConcurrentAccess(t *testing.T) {
	s := NewSingleMapStore()
	const workers = 16
	const ops = 200

	var wg sync.WaitGroup
	wg.Add(workers)
	for w := range workers {
		go func(id int) {
			defer wg.Done()
			for i := range ops {
				k := fmt.Sprintf("k%d", i%16)
				val := []byte(fmt.Sprintf("v-%d-%d", id, i))
				s.Set(k, val)
				if got, ok := s.Get(k); ok && len(got) > 0 {
					got[0] = 'Z' // Ensure concurrent output mutation does not race.
				}
				_ = s.Exists([]string{k, "k0"})
				if i%5 == 0 {
					_ = s.Del([]string{k})
				}
			}
		}(w)
	}
	wg.Wait()
}
