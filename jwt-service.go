package genericjwtservice

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type JWTService struct {
	secret     []byte
	signMethod jwt.SigningMethod
}

func NewJWTService(secret []byte, sm jwt.SigningMethod) *JWTService {
	return &JWTService{secret, sm}
}

func (j *JWTService) Validate(tokenString string, claims jwt.Claims) (jwt.Claims, error) {
	token, err := jwt.ParseWithClaims(
		tokenString,
		claims,
		func(t *jwt.Token) (any, error) {
			if t.Method.Alg() != j.signMethod.Alg() {
				return nil, fmt.Errorf("unexpected signing method: %s", t.Header["alg"])
			}
			return j.secret, nil
		},
	)

	if err != nil {
		return nil, fmt.Errorf("token parse error: %w", err)
	}

	if !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}

	return token.Claims, nil
}

func (j *JWTService) GenerateToken(claims Claims) (string, error) {
	token := jwt.NewWithClaims(j.signMethod, claims)
	return token.SignedString(j.secret)
}

func StdClaims(ttl time.Duration) jwt.RegisteredClaims {
	now := time.Now()
	return jwt.RegisteredClaims{
		ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
		IssuedAt:  jwt.NewNumericDate(now),
		NotBefore: jwt.NewNumericDate(now),
	}
}
