package model

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	MemberID string
	jwt.RegisteredClaims
}

type AccessToken struct {
	Token              string
	RefreshToken       string
	RefreshTokenExpire time.Time
	TokenExpire        time.Time
	Claims
}

type TokenRequest struct {
	MemberID    string
	TokenExp    int
	RefTokenExp int
	Key         string
}
