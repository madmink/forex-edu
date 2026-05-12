package config

import (
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

func NewGoogleOAuthConfig(
	cfg *ApplicationConfig,
) oauth2.Config {

	return oauth2.Config{
		ClientID:     cfg.GoogleConfig.ClientId,
		ClientSecret: cfg.GoogleConfig.ClientSecret,
		RedirectURL:  cfg.GoogleConfig.RedirectURL,

		Scopes: []string{
			"openid",
			"profile",
			"email",
		},

		Endpoint: google.Endpoint,
	}
}
