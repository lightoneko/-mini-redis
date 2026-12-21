package store

type Store interface {
	Set(key string, value []byte)
	Get(key string) ([]byte, bool)
	Del(keys []string) int64
	Exists(keys []string) int64
}
