package util

import (
	"context"
	"errors"
	"forex-edu/app/model"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

func GenerateToken(ctx context.Context, param model.TokenRequest) (model.AccessToken, error) {
	// Create the JWT claims, which includes the member_id and expiry time
	tokenExp := jwt.NewNumericDate(time.Now().Add(time.Duration(param.TokenExp) * time.Second))
	if param.TokenExp == 0 {
		tokenExp = nil
	}
	claims := model.Claims{
		MemberID: param.MemberID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: tokenExp,
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    param.MemberID,
		},
	}

	// Declare the token with the algorithm used for signing, and the claims
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// Create the JWT string
	tokenString, err := token.SignedString([]byte(param.Key))
	if err != nil {
		return model.AccessToken{}, err
	}

	refreshToken := uuid.New()

	return model.AccessToken{
		Token:              tokenString,
		RefreshToken:       refreshToken.String(),
		RefreshTokenExpire: time.Now().Add(time.Duration(param.RefTokenExp) * time.Second),
		Claims:             claims,
	}, nil
}

func ValidateToken(ctx context.Context, token string, jwtKey string) (string, error) {
	claims := &model.Claims{}

	// Parse the JWT string and store the result in `claims`.
	// Note that we are passing the key in this method as well. This method will return an error
	// if the token is invalid (if it has expired according to the expiry time we set on sign in),
	// or if the signature does not match
	tkn, err := jwt.ParseWithClaims(token, claims, func(token *jwt.Token) (interface{}, error) {
		return []byte(jwtKey), nil
	})
	if err != nil {
		return "", err
	}
	if !tkn.Valid {
		return "", errors.New("token is invalid")
	}

	return claims.MemberID, nil
}
