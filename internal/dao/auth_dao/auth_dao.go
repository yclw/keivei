package authdao

import (
	"context"

	"github.com/casbin/casbin/v2"
	"github.com/yclw/keivei/internal/dao"
)

type authDao struct {
	casbinEnforcer *casbin.Enforcer
}

func NewAuthDao(casbinEnforcer *casbin.Enforcer) dao.AuthDao {
	return &authDao{casbinEnforcer: casbinEnforcer}
}

// CheckProjectKey check projectKey
func (d *authDao) CheckProjectKey(ctx context.Context, projectID, projectKey string, act dao.ActLevel) (bool, error) {
	ok, err := d.casbinEnforcer.Enforce(projectKey, projectID, string(act))
	if err != nil {
		return false, err
	}
	return ok, nil
}

// AddProjectKey add projectKey
func (d *authDao) AddProjectKey(ctx context.Context, projectID, projectKey string, act dao.ActLevel) error {
	_, err := d.casbinEnforcer.AddPolicy(projectKey, projectID, string(act))
	if err != nil {
		return err
	}
	return nil
}

// RemoveProjectKey remove projectKey
func (d *authDao) RemoveProjectKey(ctx context.Context, projectID, projectKey string) error {
	_, err := d.casbinEnforcer.RemovePolicy(projectKey, projectID)
	return err
}

// GetProjectKeysByProjectID get all projectKeys by projectID
func (d *authDao) GetProjectKeysByProjectID(ctx context.Context, projectID string) (map[string]dao.ActLevel, error) {
	policies, err := d.casbinEnforcer.GetFilteredPolicy(1, projectID)
	if err != nil {
		return nil, err
	}

	subjects := make(map[string]dao.ActLevel, len(policies))
	for _, policy := range policies {
		project_key := policy[0]
		subjects[project_key] = dao.ActLevel(policy[2])
	}

	return subjects, nil
}
