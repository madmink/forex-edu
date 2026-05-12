package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"forex-edu/app/model"
	"forex-edu/app/repository/query"
	"forex-edu/config"
	"log"
	"time"
)

type userRepository struct {
	db      *sql.DB
	timeout time.Duration
}

func NewUserRepository(cfg config.DatabaseConfig, db *sql.DB) UserRepositoryInterface {
	return &userRepository{
		db:      db,
		timeout: cfg.Timeout * time.Second,
	}
}

func (u *userRepository) GetUserByProviderAndProviderUserID(ctx context.Context, provider string, providerUserID string) (*model.User, error) {

	stmt, err := u.db.PrepareContext(
		ctx,
		query.GetUserByProviderAndProviderUserID,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"prepare GetUserByProviderAndProviderUserID: %w",
			err,
		)
	}

	defer func() {
		if cErr := stmt.Close(); cErr != nil {
			log.Printf(
				"Close GetUserByProviderAndProviderUserID stmt: %v",
				cErr,
			)
		}
	}()

	var user model.User

	err = stmt.QueryRowContext(
		ctx,
		provider,
		providerUserID,
	).Scan(
		&user.ID,
		&user.Email,
		&user.DisplayName,
		&user.AvatarURL,
		&user.IsActive,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}

		return nil, fmt.Errorf(
			"query user by provider and provider_user_id: %w",
			err,
		)
	}

	return &user, nil
}

func (u *userRepository) GetUserByEmail(ctx context.Context, email string) (*model.User, error) {
	stmt, err := u.db.PrepareContext(
		ctx,
		query.GetUserByEmail,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"prepare GetUserByEmail: %w",
			err,
		)
	}

	defer func() {
		if cErr := stmt.Close(); cErr != nil {
			log.Printf(
				"Close GetUserByEmail stmt: %v",
				cErr,
			)
		}
	}()

	var user model.User

	err = stmt.QueryRowContext(
		ctx,
		email,
	).Scan(
		&user.ID,
		&user.Email,
		&user.IsActive,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}

		return nil, fmt.Errorf(
			"query user by email: %w",
			err,
		)
	}

	return &user, nil
}

func (u *userRepository) InsertUser(ctx context.Context, user model.User) error {

	stmt, err := u.db.PrepareContext(
		ctx,
		query.InsertUser,
	)
	if err != nil {
		return fmt.Errorf(
			"prepare InsertUser: %w",
			err,
		)
	}

	defer func() {
		if cErr := stmt.Close(); cErr != nil {
			log.Printf(
				"Close InsertUser stmt: %v",
				cErr,
			)
		}
	}()

	_, err = stmt.ExecContext(
		ctx,
		user.ID,
		user.Email,
		user.AvatarURL,
		user.DisplayName,
		user.IsActive,
		user.CreatedAt,
		user.LastLoginAt,
	)

	if err != nil {
		return fmt.Errorf(
			"exec InsertUser: %w",
			err,
		)
	}

	return nil
}

func (u *userRepository) InsertAuthIdentity(ctx context.Context, authIdentity model.AuthIdentity) error {

	stmt, err := u.db.PrepareContext(
		ctx,
		query.InsertAuthIdentity,
	)
	if err != nil {
		return fmt.Errorf(
			"prepare InsertAuthIdentity: %w",
			err,
		)
	}

	defer func() {
		if cErr := stmt.Close(); cErr != nil {
			log.Printf(
				"Close InsertAuthIdentity stmt: %v",
				cErr,
			)
		}
	}()

	_, err = stmt.ExecContext(
		ctx,
		authIdentity.ID,
		authIdentity.UserID,
		authIdentity.Provider,
		authIdentity.ProviderUserID,
		authIdentity.EmailAtSignup,
	)

	if err != nil {
		return fmt.Errorf(
			"exec InsertAuthIdentity: %w",
			err,
		)
	}

	return nil
}

func (u *userRepository) UpdateUserLastLoginAndProfile(ctx context.Context, user model.User) error {

	stmt, err := u.db.PrepareContext(
		ctx,
		query.UpdateUserLastLoginAndProfile,
	)
	if err != nil {
		return fmt.Errorf(
			"prepare UpdateUserLastLoginAndProfile: %w",
			err,
		)
	}

	defer func() {
		if cErr := stmt.Close(); cErr != nil {
			log.Printf(
				"Close UpdateUserLastLoginAndProfile stmt: %v",
				cErr,
			)
		}
	}()

	_, err = stmt.ExecContext(
		ctx,
		user.DisplayName,
		user.AvatarURL,
		user.ID,
	)

	if err != nil {
		return fmt.Errorf(
			"exec UpdateUserLastLoginAndProfile: %w",
			err,
		)
	}

	return nil
}
