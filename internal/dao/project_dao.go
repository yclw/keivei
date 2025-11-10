package dao

import (
	"context"
	"time"
)

type Project struct {
	ID          string
	OwnerID     string
	Name        string
	Description string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type ProjectDao interface {
	CreateProject(ctx context.Context, project *Project) error
	GetProjectByID(ctx context.Context, projectID string) (*Project, error)
	ExistProject(ctx context.Context, ownerID string, projectID string) (*Project, error)
	GetProjectsByOwnerID(ctx context.Context, ownerID string) ([]*Project, error)
	UpdateProject(ctx context.Context, projectID string, ownerID string, project *Project) error
	DeleteProject(ctx context.Context, projectID string, ownerID string) error
}
