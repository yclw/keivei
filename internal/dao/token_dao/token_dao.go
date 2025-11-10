package tokendao

import (
	"context"
	"errors"

	"github.com/golang-jwt/jwt/v5"
	"github.com/yclw/keivei/internal/dao"
	"github.com/yclw/yga-jwt/token"
)

type AccessTokenIdentity struct {
	UserID string `json:"user_id"`
}

type AccessTokenClaims struct {
	Identity AccessTokenIdentity `json:"Identity"`
	jwt.RegisteredClaims
}

type tokenDao struct {
	AccessTokenHandler *token.JwtHandler
}

func NewDao(accessTokenConfig *token.TokenConfig) dao.TokenDao {
	return &tokenDao{
		AccessTokenHandler: token.NewJwtHandler(accessTokenConfig, jwt.SigningMethodHS256, &AccessTokenClaims{}),
	}
}

func (d *tokenDao) GenerateToken(ctx context.Context, userID string) (string, error) {
	accessToken, _, err := d.AccessTokenHandler.CreateToken(ctx, &AccessTokenClaims{Identity: AccessTokenIdentity{UserID: userID}})
	if err != nil {
		return "", err
	}
	return accessToken, nil
}

func (d *tokenDao) VerifyToken(ctx context.Context, token string) (string, error) {
	ok, identity, err := d.AccessTokenHandler.VerifyToken(ctx, token)
	if err != nil {
		return "", err
	}
	if !ok {
		return "", errors.New("invalid token")
	}
	return identity.(*AccessTokenClaims).Identity.UserID, nil
}
