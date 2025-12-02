# generic-jwt-service

A small wrapper around github.com/golang-jwt/jwt/v5 to simplify generating and validating JWTs.

Quick start

1. Install
   go get github.com/ayayaakasvin/generic-jwt-service

2. Create a service and use it

```go
package main

import (
	"fmt"
	"time"

	genericjwtservice "github.com/ayayaakasvin/generic-jwt-service"
	"github.com/golang-jwt/jwt/v5"
)

type MyClaims struct {
	UserID int
	jwt.RegisteredClaims
}

func main() {
	svc := genericjwtservice.NewJWTService([]byte("your-secret"), jwt.SigningMethodHS256)

	claims := MyClaims{
		UserID: 123,
		RegisteredClaims: genericjwtservice.StdClaims(15 * time.Minute),
	}

	tokenStr, err := svc.GenerateToken(claims)
	if err != nil {
		panic(err)
	}
	fmt.Println("token:", tokenStr)

	validated, err := svc.Validate(tokenStr, &MyClaims{})
	if err != nil {
		panic(err)
	}

	cl, ok := validated.(*MyClaims)
	if !ok {
		panic("unexpected claims type")
	}
	fmt.Printf("validated claims: %+v\n", cl)
}
```

API (summary)
- NewJWTService(secret []byte, sm jwt.SigningMethod) *JWTService
- (*JWTService) GenerateToken(claims Claims) (string, error)
- (*JWTService) Validate(tokenString string, claims jwt.Claims) (jwt.Claims, error)
- StdClaims(ttl time.Duration) jwt.RegisteredClaims

Testing
- Run tests from module root:
  go test ./...

Notes
- When calling Validate pass a pointer to your claims value so the library can populate it (e.g. &MyClaims{}).
- StdClaims returns common registered claims with IssuedAt/NotBefore/ExpiresAt set relative to now.

Ik docs are created by AI, who cares