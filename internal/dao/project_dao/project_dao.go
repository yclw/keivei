package projectdao

import (
	"context"
	"database/sql"
	"errors"

	"github.com/yclw/keivei/internal/dao"
	db "github.com/yclw/keivei/internal/db/sqlc"
)

type projectDao struct {
	db *db.Queries
}

func NewDao(dbx db.DBTX) dao.ProjectDao {
	queries := db.New(dbx)
	return &projectDao{db: queries}
}

func (d *projectDao) CreateProject(ctx context.Context, project *dao.Project) error {
	return d.db.CreateProject(ctx, db.CreateProjectParams{
		OwnerID:     project.OwnerID,
		Name:        project.Name,
		Description: project.Description,
	})
}

func (d *projectDao) ExistProject(ctx context.Context, ownerID string, projectID string) (*dao.Project, error) {
	project, err := d.db.GetProjectByID(ctx, projectID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("project not found")
		}
		return nil, err
	}
	if project.OwnerID != ownerID {
		return nil, errors.New("project not found")
	}
	return &dao.Project{
		ID:          project.ID,
		OwnerID:     project.OwnerID,
		Name:        project.Name,
		Description: project.Description,
	}, nil
}

func (d *projectDao) GetProjectByID(ctx context.Context, projectID string) (*dao.Project, error) {
	project, err := d.db.GetProjectByID(ctx, projectID)
	if err != nil {
		return nil, err
	}
	return &dao.Project{
		ID:          project.ID,
		OwnerID:     project.OwnerID,
		Name:        project.Name,
		Description: project.Description,
	}, nil
}

func (d *projectDao) GetProjectsByOwnerID(ctx context.Context, ownerID string) ([]*dao.Project, error) {
	projects, err := d.db.GetProjectsByOwnerID(ctx, ownerID)
	if err != nil {
		return nil, err
	}
	result := make([]*dao.Project, len(projects))
	for i, project := range projects {
		result[i] = &dao.Project{
			ID:          project.ID,
			OwnerID:     project.OwnerID,
			Name:        project.Name,
			Description: project.Description,
			CreatedAt:   project.CreatedAt,
			UpdatedAt:   project.UpdatedAt,
		}
	}
	return result, nil
}

func (d *projectDao) UpdateProject(ctx context.Context, projectID string, ownerID string, project *dao.Project) error {
	return d.db.UpdateProject(ctx, db.UpdateProjectParams{
		ID:          projectID,
		OwnerID:     ownerID,
		Name:        project.Name,
		Description: project.Description,
	})
}

func (d *projectDao) DeleteProject(ctx context.Context, projectID string, ownerID string) error {
	return d.db.DeleteProject(ctx, db.DeleteProjectParams{
		ID:      projectID,
		OwnerID: ownerID,
	})
}
