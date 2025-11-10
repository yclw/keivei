package userdao

import (
	"context"

	"github.com/yclw/keivei/internal/dao"
	db "github.com/yclw/keivei/internal/db/sqlc"
)

type userDao struct {
	db *db.Queries
}

func NewDao(dbx db.DBTX) dao.UserDao {
	queries := db.New(dbx)
	return &userDao{db: queries}
}

func (d *userDao) CreateUser(ctx context.Context, user *dao.User) error {
	return d.db.CreateUser(ctx, db.CreateUserParams{
		Username: user.Username,
		Password: user.Password,
	})
}

func (d *userDao) GetUserByID(ctx context.Context, userID string) (*dao.User, error) {
	user, err := d.db.GetUserByUID(ctx, userID)
	if err != nil {
		return nil, err
	}

	return &dao.User{
		ID:        user.ID,
		Username:  user.Username,
		Password:  user.Password,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}, nil
}

func (d *userDao) GetUserByUsernameAndPassword(ctx context.Context, username, password string) (*dao.User, error) {
	user, err := d.db.GetUserByUsername(ctx, username)
	if err != nil {
		return nil, err
	}

	return &dao.User{
		ID:        user.ID,
		Username:  user.Username,
		Password:  user.Password,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}, nil
}

func (d *userDao) UpdateUser(ctx context.Context, user *dao.User) error {
	return d.db.UpdateUser(ctx, db.UpdateUserParams{
		ID:       user.ID,
		Username: user.Username,
		Password: user.Password,
	})
}

func (d *userDao) DeleteUser(ctx context.Context, userID string) error {
	return d.db.DeleteUser(ctx, userID)
}
