package dao

import "context"

type ActLevel string

const (
	ActLevelRead  ActLevel = "2" // read
	ActLevelWrite ActLevel = "1" // write
	ActLevelAdmin ActLevel = "0" // admin
)

type AuthDao interface {
	CheckProjectKey(ctx context.Context, projectID, projectKey string, act ActLevel) (bool, error)
	AddProjectKey(ctx context.Context, projectID, projectKey string, act ActLevel) error
	RemoveProjectKey(ctx context.Context, projectID, projectKey string) error
	GetProjectKeysByProjectID(ctx context.Context, projectID string) (map[string]ActLevel, error)
}
