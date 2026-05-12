package service

import "context"

type UserServiceInterface interface {
	GenerateGoogleOAuthURL(ctx context.Context) (string, string, int, error)
	GoogleCallback(ctx context.Context, code string, state string, cookieState string) (string, int, error)
}
