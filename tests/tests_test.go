package tests

import (
	"testing"
	"time"

	genericjwtservice "github.com/ayayaakasvin/generic-jwt-service"
	"github.com/golang-jwt/jwt/v5"
)

const (
	secret = "67"
	ttl    = time.Minute * 5
)

type TestClaims struct {
	Id   int
	Word string

	jwt.RegisteredClaims
}

func TestValueIsCorrect(t *testing.T) {
	jwtS := genericjwtservice.NewJWTService([]byte(secret), jwt.SigningMethodHS256)

	claim := TestClaims{
		Id:               67,
		Word:             "hello",
		RegisteredClaims: genericjwtservice.StdClaims(ttl),
	}

	token, err := jwtS.GenerateToken(claim)
	if err != nil {
		t.Fatalf("failed to generate token: %s", err.Error())
		return
	}

	t.Logf("Token: %s", token)

	cl, err := jwtS.Validate(token, &TestClaims{})
	if err != nil {
		t.Fatalf("failed to validate token: %s", err.Error())
		return
	}

	t.Logf("claims of validation: %v", cl)

	claims, ok := cl.(*TestClaims)
	if !ok {
		t.Fatalf("failed to cast claims to *TestClaims")
		return
	}

	clSlice, err := claims.GetAudience()
	if err != nil {
		t.Fatalf("failed to get audience: %s", err.Error())
		return
	}

	t.Logf("Claims len: %d", len(clSlice))

	if claims.Id != 67 || claims.Word != "hello" {
		t.Fatalf("invalid values: %d %s", claims.Id, claims.Word)
		return
	}
}
