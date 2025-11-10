package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/yclw/keivei/internal/dao"
)

type Project = dao.Project
type ActLevel = dao.ActLevel

type ProjectService struct {
	projectDao dao.ProjectDao
	authDao    dao.AuthDao
}

func NewProjectService(projectDao dao.ProjectDao, authDao dao.AuthDao) *ProjectService {
	return &ProjectService{projectDao: projectDao, authDao: authDao}
}

// CreateProject 创建项目
func (s *ProjectService) CreateProject(ctx context.Context, userID, projectName string, description string) error {
	return s.projectDao.CreateProject(ctx, &Project{
		OwnerID:     userID,
		Name:        projectName,
		Description: description,
	})
}

// ListProject 列表查询
func (s *ProjectService) ListProject(ctx context.Context, userID string, page, pageSize int) ([]*Project, error) {
	return s.projectDao.GetProjectsByOwnerID(ctx, userID)
}

// DeleteProject 删除项目
func (s *ProjectService) DeleteProject(ctx context.Context, userID, projectID string) error {
	return s.projectDao.DeleteProject(ctx, projectID, userID)
}

// CreateProjectKey 创建项目密钥
func (s *ProjectService) CreateProjectKey(ctx context.Context, userID, projectID string, actLevel ActLevel) (string, error) {
	project, err := s.projectDao.ExistProject(ctx, userID, projectID)
	if err != nil {
		return "", err
	}
	projectKey := uuid.New().String()
	err = s.authDao.AddProjectKey(ctx, project.ID, projectKey, actLevel)
	if err != nil {
		return "", err
	}
	return projectKey, nil
}

// DeleteProjectKey 删除项目密钥
func (s *ProjectService) DeleteProjectKey(ctx context.Context, userID, projectID, projectKey string) error {
	_, err := s.projectDao.ExistProject(ctx, userID, projectID)
	if err != nil {
		return err
	}
	return s.authDao.RemoveProjectKey(ctx, projectID, projectKey)
}

// ListProjectKeys 列出项目密钥
func (s *ProjectService) ListProjectKeys(ctx context.Context, userID, projectID string) (map[string]ActLevel, error) {
	_, err := s.projectDao.ExistProject(ctx, userID, projectID)
	if err != nil {
		return nil, err
	}
	return s.authDao.GetProjectKeysByProjectID(ctx, projectID)
}
