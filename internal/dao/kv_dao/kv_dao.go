package kvdao

import (
	"github.com/minio/minio-go/v7"
	"github.com/redis/go-redis/v9"
	"github.com/yclw/keivei/internal/dao"
	"github.com/yclw/kvgo"
	redis_manager "github.com/yclw/kvgo/kv_manager/redis"
	kvfile "github.com/yclw/kvgo/value/file"
	kvstring "github.com/yclw/kvgo/value/string"
)

type kvDao struct {
	kv *kvgo.KV
}

func NewDao(redis *redis.Client, minio *minio.Client) dao.KvDao {
	kv_manager := redis_manager.NewRedisManager("keivei", redis)
	manager := kvgo.NewManager(kv_manager)
	kv := kvgo.NewKV(manager)
	kv.RegisterHandler(kvstring.StringType, kvstring.NewStringHandler(redis))
	kv.RegisterHandler(kvfile.FileType, kvfile.NewFileHandler(minio))
	return &kvDao{kv: kv}
}

func (dao *kvDao) Set(namespace string, key string, val kvgo.Value, opts ...kvgo.Option) error {
	return dao.kv.Set(namespace, key, val, opts...)
}

func (dao *kvDao) Get(namespace string, key string, opts ...kvgo.Option) (kvgo.Value, error) {
	return dao.kv.Get(namespace, key, opts...)
}

func (dao *kvDao) Delete(namespace string, key string, opts ...kvgo.Option) error {
	return dao.kv.Delete(namespace, key, opts...)
}

func (dao *kvDao) ListKeys(namespace string, opts ...kvgo.Option) ([]string, error) {
	return dao.kv.ListKeys(namespace, opts...)
}
