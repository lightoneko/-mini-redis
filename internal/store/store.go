package store

import "time"

type Store interface {
	Set(key string, value []byte)
	Get(key string) ([]byte, bool)
	Del(keys []string) int64
	Exists(keys []string) int64
	SetWithTTL(key string, value []byte, ttl time.Duration)
	Expire(key string, ttl time.Duration) bool
	PTTL(key string) int64
	Persist(key string) bool
}
