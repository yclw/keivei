package service

import (
	"context"
	"errors"

	"github.com/yclw/keivei/internal/dao"
	"github.com/yclw/kvgo"
	kvfile "github.com/yclw/kvgo/value/file"
	kvstring "github.com/yclw/kvgo/value/string"
)

type Value = kvgo.Value
type StringValue = kvstring.StringValue
type FileValue = kvfile.FileValue
type Type = kvgo.Type

type KvService struct {
	projectDao dao.ProjectDao
	kvDao      dao.KvDao
	authDao    dao.AuthDao
}

func NewKvService(projectDao dao.ProjectDao, kvDao dao.KvDao, authDao dao.AuthDao) *KvService {
	return &KvService{projectDao: projectDao, kvDao: kvDao, authDao: authDao}
}

// SetKv 插入或更新键值对
func (s *KvService) SetKv(ctx context.Context, userID, projectID, key string, value Value, typ Type) error {
	ok, err := s.authDao.CheckProjectKey(ctx, projectID, userID, dao.ActLevelWrite)
	if err != nil {
		return err
	}
	if !ok {
		_, err := s.projectDao.ExistProject(ctx, userID, projectID)
		if err != nil {
			return errors.New("permission denied")
		}
	}
	return s.kvDao.Set(projectID, key, value, kvgo.WithContext(ctx))
}

// GetKv 获取键值对
func (s *KvService) GetKv(ctx context.Context, userID, projectID, key string) (kvgo.Value, error) {
	ok, err := s.authDao.CheckProjectKey(ctx, projectID, userID, dao.ActLevelRead)
	if err != nil {
		return nil, err
	}
	if !ok {
		_, err := s.projectDao.ExistProject(ctx, userID, projectID)
		if err != nil {
			return nil, errors.New("permission denied")
		}
	}
	return s.kvDao.Get(projectID, key, kvgo.WithContext(ctx))
}

// BatchGetKv 批量获取键值对
func (s *KvService) BatchGetKv(ctx context.Context, userID, projectID string, keys []string) (map[string]kvgo.Value, error) {
	ok, err := s.authDao.CheckProjectKey(ctx, projectID, userID, dao.ActLevelRead)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errors.New("permission denied")
	}
	entries := make(map[string]kvgo.Value, 0)
	for _, key := range keys {
		value, err := s.kvDao.Get(projectID, key, kvgo.WithContext(ctx))
		if err != nil {
			return nil, err
		}
		entries[key] = value
	}
	return entries, nil
}

// DeleteKv 删除键值对
func (s *KvService) DeleteKv(ctx context.Context, userID, projectID, key string) error {
	ok, err := s.authDao.CheckProjectKey(ctx, projectID, userID, dao.ActLevelWrite)
	if err != nil {
		return err
	}
	if !ok {
		_, err := s.projectDao.ExistProject(ctx, userID, projectID)
		if err != nil {
			return errors.New("permission denied")
		}
	}
	return s.kvDao.Delete(projectID, key, kvgo.WithContext(ctx))
}

// ListKv 分页查询
func (s *KvService) ListKv(ctx context.Context, userID, projectID string, page, pageSize int) ([]string, error) {
	ok, err := s.authDao.CheckProjectKey(ctx, projectID, userID, dao.ActLevelAdmin)
	if err != nil {
		return nil, err
	}
	if !ok {
		_, err := s.projectDao.ExistProject(ctx, userID, projectID)
		if err != nil {
			return nil, errors.New("permission denied")
		}
	}
	return s.kvDao.ListKeys(projectID, kvgo.WithContext(ctx))
}
