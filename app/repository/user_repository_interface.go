package repository

import (
	"context"
	"forex-edu/app/model"
)

type UserRepositoryInterface interface {
	GetUserByProviderAndProviderUserID(ctx context.Context, provider string, providerUserID string) (*model.User, error)
	GetUserByEmail(ctx context.Context, email string) (*model.User, error)
	InsertUser(ctx context.Context, user model.User) error
	InsertAuthIdentity(ctx context.Context, authIdentity model.AuthIdentity) error
	UpdateUserLastLoginAndProfile(ctx context.Context, user model.User) error
}
