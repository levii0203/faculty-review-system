package jwt

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/levii0203/faculty-review/user-service/graph/model"
)

var SECRET_KEY []byte = []byte("faculty-review")

type JWTClaim  struct {
	User model.User
	jwt.RegisteredClaims
}

func JWTSign(user model.User) (string,error) {
	claims := &JWTClaim{
		User: user,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(60*time.Second)),
			Issuer: "levii0203",
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256,claims)
	tokenStr , err := token.SignedString(SECRET_KEY)
	if err!=nil {
		return "",nil
	}
	return tokenStr,nil
}