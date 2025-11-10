package dao

import "github.com/yclw/kvgo"

type KvDao interface {
	Set(namespace string, key string, val kvgo.Value, opts ...kvgo.Option) error
	Get(namespace string, key string, opts ...kvgo.Option) (kvgo.Value, error)
	Delete(namespace string, key string, opts ...kvgo.Option) error
	ListKeys(namespace string, opts ...kvgo.Option) ([]string, error)
}
