package dao

import (
	"context"
)

type TokenDao interface {
	GenerateToken(ctx context.Context, userID string) (string, error)
	VerifyToken(ctx context.Context, token string) (string, error)
}
