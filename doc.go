// Package genericjwtservice provides a small wrapper around github.com/golang-jwt/jwt/v5.
// It simplifies creating and validating JWTs by exposing a lightweight JWTService.
//
// Usage (short):
//   // create service
//   svc := NewJWTService([]byte("secret"), jwt.SigningMethodHS256)
//
//   // generate token from custom claims (must implement jwt.Claims)
//   tokStr, err := svc.GenerateToken(myClaims)
//
//   // validate token and populate a pointer-to-claims
//   validated, err := svc.Validate(tokStr, &MyClaims{})
//
// Public API (main):
//   - NewJWTService(secret []byte, sm jwt.SigningMethod) *JWTService
//   - (*JWTService) GenerateToken(claims Claims) (string, error)
//   - (*JWTService) Validate(tokenString string, claims jwt.Claims) (jwt.Claims, error)
//   - StdClaims(ttl time.Duration) jwt.RegisteredClaims
//
// Notes:
//   - Pass a pointer to your claims type when calling Validate (e.g. &MyClaims{}).
//   - StdClaims returns common registered claims (iat, nbf, exp) with a TTL.
package genericjwtservice