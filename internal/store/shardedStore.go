package store

import (
	"bytes"
	"sync"
)

const shardNum int = 64

type shard struct {
	_    [32]byte
	mu   sync.RWMutex
	data map[string][]byte
}

type ShardedStore struct {
	shards []shard
}

func NewShardedStore() *ShardedStore {

	sds := ShardedStore{
		shards: make([]shard, shardNum),
	}

	for i := 0; i < shardNum; i++ {
		sds.shards[i].data = make(map[string][]byte)
	}
	return &sds
}

func (s *ShardedStore) Set(key string, value []byte) {
	whichShard := hashStringToShard(key)

	s.shards[whichShard].mu.Lock()
	defer s.shards[whichShard].mu.Unlock()

	toStore := bytes.Clone(value)

	s.shards[whichShard].data[key] = toStore
}

func (s *ShardedStore) Get(key string) ([]byte, bool) {
	whichShard := hashStringToShard(key)

	s.shards[whichShard].mu.RLock()
	defer s.shards[whichShard].mu.RUnlock()

	value, ok := s.shards[whichShard].data[key]
	if !ok {
		return nil, false
	}

	toStore := bytes.Clone(value)

	return toStore, true
}
func (s *ShardedStore) Del(keys []string) int64 {
	//我想了想，把一个shard里的统一处理应该会好过每个hash锁一次处理一次
	//如果是从这个角度出发 要减少锁的话 我想再加一层缓冲层 让这里面的读完了再一次性加锁处理
	//但是如果直接为了每个Del就创建64个slice， 好像又不是很值得 或许得出现某个shard再创建对应的slice
	// 到时候还是得看哪种方案耗时小

	count := 0

	for i := 0; i < len(keys); i++ {
		whichShard := hashStringToShard(keys[i])
		func(key string) {
			s.shards[whichShard].mu.Lock()
			defer s.shards[whichShard].mu.Unlock()

			_, ok := s.shards[whichShard].data[key]
			if !ok {
				return
			}

			delete(s.shards[whichShard].data, key)
			count++
		}(keys[i])
	}

	return int64(count)
}
func (s *ShardedStore) Exists(keys []string) int64 {

	count := 0

	for i := 0; i < len(keys); i++ {
		whichShard := hashStringToShard(keys[i])
		func(key string) {
			s.shards[whichShard].mu.RLock()
			defer s.shards[whichShard].mu.RUnlock()

			_, ok := s.shards[whichShard].data[key]
			if !ok {
				return
			}

			count++
		}(keys[i])
	}

	return int64(count)
}

const hPrime uint32 = uint32(16777619)

func hashStringToShard(key string) (val int) {
	hVal := uint32(2166136261)
	for i := 0; i < len(key); i++ {
		hVal ^= uint32(key[i])
		hVal *= hPrime
	}

	val = int(hVal & (uint32(shardNum) - 1))
	return val
}
