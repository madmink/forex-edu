package service

import (
	"context"
	"fmt"
	"forex-edu/app/model"
	"forex-edu/app/repository"
	"forex-edu/config"
	"forex-edu/util"
	"net/http"

	"github.com/google/uuid"
	"golang.org/x/oauth2"
	"google.golang.org/api/idtoken"
)

type userServiceImpl struct {
	cfg               *config.ApplicationConfig
	googleOAuthConfig oauth2.Config
	userRepo          repository.UserRepositoryInterface
}

func NewUserServiceImpl(
	cfg *config.ApplicationConfig,
	googleOAuthConfig oauth2.Config,
	userRepo repository.UserRepositoryInterface,
) UserServiceInterface {
	return &userServiceImpl{
		cfg:               cfg,
		googleOAuthConfig: googleOAuthConfig,
		userRepo:          userRepo,
	}
}

func (u *userServiceImpl) GenerateGoogleOAuthURL(ctx context.Context) (string, string, int, error) {
	state, err := util.GenerateRandomState(32)
	if err != nil {
		return "", "", http.StatusInternalServerError,
			fmt.Errorf("generate oauth state: %w", err)
	}

	authURL := u.googleOAuthConfig.AuthCodeURL(
		state,
	)

	return authURL, state, http.StatusFound, nil
}

func (u *userServiceImpl) GoogleCallback(ctx context.Context, code string, state string, cookieState string) (string, int, error) {

	// ----------------------------------------------------------------
	// 1. Validate OAuth state (CSRF protection)
	// ----------------------------------------------------------------
	if state != cookieState {
		return "",
			http.StatusBadRequest,
			fmt.Errorf("invalid oauth state")
	}

	// ----------------------------------------------------------------
	// 2. Exchange authorization code -> Google token
	// ----------------------------------------------------------------
	token, err := u.googleOAuthConfig.Exchange(
		ctx,
		code,
	)

	if err != nil {
		return "",
			http.StatusUnauthorized,
			fmt.Errorf("exchange google token: %w", err)
	}

	// ----------------------------------------------------------------
	// 3. Extract id_token
	// ----------------------------------------------------------------
	rawIDToken, ok := token.Extra("id_token").(string)
	if !ok {
		return "",
			http.StatusUnauthorized,
			fmt.Errorf("missing id_token")
	}

	// ----------------------------------------------------------------
	// 4. Validate Google id_token
	// ----------------------------------------------------------------
	payload, err := idtoken.Validate(
		ctx,
		rawIDToken,
		u.cfg.GoogleConfig.ClientId,
	)

	if err != nil {
		return "",
			http.StatusUnauthorized,
			fmt.Errorf("validate google id_token: %w", err)
	}

	// ----------------------------------------------------------------
	// 5. Extract Google claims
	// ----------------------------------------------------------------
	email, _ := payload.Claims["email"].(string)
	name, _ := payload.Claims["name"].(string)
	picture, _ := payload.Claims["picture"].(string)
	sub, _ := payload.Claims["sub"].(string)

	if email == "" || sub == "" {
		return "",
			http.StatusUnauthorized,
			fmt.Errorf("invalid google claims")
	}

	// ----------------------------------------------------------------
	// 6. Check existing auth identity
	// ----------------------------------------------------------------
	existingUser, err :=
		u.userRepo.GetUserByProviderAndProviderUserID(
			ctx,
			"google",
			sub,
		)

	if err != nil {
		return "",
			http.StatusInternalServerError,
			fmt.Errorf(
				"GetUserByProviderAndProviderUserID: %w",
				err,
			)
	}

	// ----------------------------------------------------------------
	// EXISTING USER LOGIN FLOW
	// ----------------------------------------------------------------
	if existingUser != nil {

		existingUser.DisplayName = name

		if picture != "" {
			existingUser.AvatarURL = &picture
		}

		err = u.userRepo.UpdateUserLastLoginAndProfile(
			ctx,
			*existingUser,
		)

		if err != nil {
			return "",
				http.StatusInternalServerError,
				fmt.Errorf(
					"UpdateUserLastLoginAndProfile: %w",
					err,
				)
		}

		// ------------------------------------------------------------
		// Generate JWT
		// ------------------------------------------------------------
		accessToken, err := util.GenerateToken(
			ctx,
			model.TokenRequest{
				MemberID:    existingUser.ID,
				TokenExp:    u.cfg.JWTConfig.AccessTokenExp,
				RefTokenExp: u.cfg.JWTConfig.RefreshTokenExp,
				Key:         u.cfg.JWTConfig.SecretKey,
			},
		)

		if err != nil {
			return "",
				http.StatusInternalServerError,
				fmt.Errorf(
					"GenerateToken: %w",
					err,
				)
		}

		return accessToken.Token, http.StatusOK, nil
	}

	// ----------------------------------------------------------------
	// 7. Defensive email lookup
	// ----------------------------------------------------------------
	emailUser, err := u.userRepo.GetUserByEmail(
		ctx,
		email,
	)

	if err != nil {
		return "",
			http.StatusInternalServerError,
			fmt.Errorf(
				"GetUserByEmail: %w",
				err,
			)
	}

	var userID string

	// ----------------------------------------------------------------
	// EXISTING EMAIL USER
	// ----------------------------------------------------------------
	if emailUser != nil {

		userID = emailUser.ID

	} else {

		// ------------------------------------------------------------
		// 8. Create new user
		// ------------------------------------------------------------
		userID = uuid.NewString()

		var avatarURL *string

		if picture != "" {
			avatarURL = &picture
		}

		newUser := model.User{
			ID:          userID,
			Email:       email,
			DisplayName: name,
			AvatarURL:   avatarURL,
			IsActive:    true,
		}

		err = u.userRepo.InsertUser(
			ctx,
			newUser,
		)

		if err != nil {
			return "",
				http.StatusInternalServerError,
				fmt.Errorf(
					"InsertUser: %w",
					err,
				)
		}
	}

	// ----------------------------------------------------------------
	// 9. Create auth identity
	// ----------------------------------------------------------------
	authIdentity := model.AuthIdentity{
		ID:             uuid.NewString(),
		UserID:         userID,
		Provider:       "google",
		ProviderUserID: sub,
		EmailAtSignup:  email,
	}

	err = u.userRepo.InsertAuthIdentity(
		ctx,
		authIdentity,
	)

	if err != nil {
		return "",
			http.StatusInternalServerError,
			fmt.Errorf(
				"InsertAuthIdentity: %w",
				err,
			)
	}

	// ----------------------------------------------------------------
	// 10. Generate JWT
	// ----------------------------------------------------------------
	accessToken, err := util.GenerateToken(
		ctx,
		model.TokenRequest{
			MemberID:    userID,
			TokenExp:    u.cfg.JWTConfig.AccessTokenExp,
			RefTokenExp: u.cfg.JWTConfig.RefreshTokenExp,
			Key:         u.cfg.JWTConfig.SecretKey,
		},
	)

	if err != nil {
		return "",
			http.StatusInternalServerError,
			fmt.Errorf(
				"GenerateToken: %w",
				err,
			)
	}

	return accessToken.Token, http.StatusOK, nil
}
