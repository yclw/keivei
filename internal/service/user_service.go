package service

import (
	"context"

	"github.com/yclw/keivei/internal/dao"
)

type UserService struct {
	userDao  dao.UserDao
	tokenDao dao.TokenDao
}

func NewUserService(userDao dao.UserDao, tokenDao dao.TokenDao) *UserService {
	return &UserService{
		userDao:  userDao,
		tokenDao: tokenDao,
	}
}

type User = dao.User

// Login
func (s *UserService) Login(ctx context.Context, username, password string) (string, error) {
	user, err := s.userDao.GetUserByUsernameAndPassword(ctx, username, password)
	if err != nil {
		return "", err
	}
	return s.tokenDao.GenerateToken(ctx, user.ID)
}

// Logout
func (s *UserService) Logout(ctx context.Context, userID string) error {
	return nil
}

// GetUserInfo
func (s *UserService) GetUserInfo(ctx context.Context, userID string) (*User, error) {
	return s.userDao.GetUserByID(ctx, userID)
}

// UpdateUserInfo
func (s *UserService) UpdateUserInfo(ctx context.Context, user *User) error {
	return s.userDao.UpdateUser(ctx, user)
}

// Register
func (s *UserService) Register(ctx context.Context, user *User) error {
	return s.userDao.CreateUser(ctx, user)
}

// Cancel
func (s *UserService) Cancel(ctx context.Context, userID string) error {
	return s.userDao.DeleteUser(ctx, userID)
}

// JwtMiddleware A middleware that validates the JWT token and applies the user id to the context
func (s *UserService) JwtMiddleware(ctx context.Context, token string) (string, error) {
	userID, err := s.tokenDao.VerifyToken(ctx, token)
	if err != nil {
		return "", err
	}
	return userID, nil
}
