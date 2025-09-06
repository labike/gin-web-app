package jwt

import (
	"errors"
	"time"

	"github.com/dgrijalva/jwt-go"
)

const TokenExpireDuration = time.Hour * 2

var mySecret = []byte("@#T$Y$#YY$RHGetgqt2asfr2r1rbvcnh&*O")

type JwtParam struct {
	UserID   int64  `json:"user_id"`
	Username string `json:"username"`
	jwt.StandardClaims
}

func GetToken(userID int64, username string) (string, error) {
	c := JwtParam{
		userID,
		username,
		jwt.StandardClaims{
			ExpiresAt: time.Now().Add(TokenExpireDuration).Unix(),
			Issuer:    "gin_webapp",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, c)
	return token.SignedString(mySecret)
}

func ParseToken(tokenString string) (*JwtParam, error) {
	token, err := jwt.ParseWithClaims(tokenString, &JwtParam{}, func(token *jwt.Token) (interface{}, error) {
		return mySecret, nil
	})
	if err != nil {
		return nil, err
	}
	if claims, ok := token.Claims.(*JwtParam); ok && token.Valid {
		return claims, nil
	}
	return nil, errors.New("invalid token")
}
