package genericjwtservice

import "github.com/golang-jwt/jwt/v5"

type Claims interface {
	jwt.Claims
}