package handler

import (
	"forex-edu/app/service"
	"net/http"
)

type userHandler struct {
	userService service.UserServiceInterface
}

func NewUserHandler(userService service.UserServiceInterface) UserHandler {
	return &userHandler{
		userService: userService,
	}
}

func (u *userHandler) UserRegistration(w http.ResponseWriter, r *http.Request) {

	authURL, state, status, err :=
		u.userService.GenerateGoogleOAuthURL(
			r.Context(),
		)

	if err != nil {
		http.Error(
			w,
			err.Error(),
			status,
		)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "oauth_state",
		Value:    state,
		Path:     "/",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   300,
	})

	http.Redirect(
		w,
		r,
		authURL,
		http.StatusFound,
	)
}

func (u *userHandler) GoogleCallback(
	w http.ResponseWriter,
	r *http.Request,
) {

	// ------------------------------------------------------------
	// 1. Read Google callback query params
	// ------------------------------------------------------------
	code := r.URL.Query().Get("code")
	state := r.URL.Query().Get("state")

	if code == "" {
		http.Error(
			w,
			"missing authorization code",
			http.StatusBadRequest,
		)
		return
	}

	if state == "" {
		http.Error(
			w,
			"missing oauth state",
			http.StatusBadRequest,
		)
		return
	}

	// ------------------------------------------------------------
	// 2. Read stored oauth_state cookie
	// ------------------------------------------------------------
	oauthCookie, err := r.Cookie("oauth_state")
	if err != nil {
		http.Error(
			w,
			"missing oauth state cookie",
			http.StatusBadRequest,
		)
		return
	}

	// ------------------------------------------------------------
	// 3. Execute callback service
	// ------------------------------------------------------------
	jwtToken, status, err := u.userService.GoogleCallback(
		r.Context(),
		code,
		state,
		oauthCookie.Value,
	)

	if err != nil {
		http.Error(
			w,
			err.Error(),
			status,
		)
		return
	}

	// ------------------------------------------------------------
	// 4. Store JWT in secure cookie
	// ------------------------------------------------------------
	http.SetCookie(w, &http.Cookie{
		Name:     "access_token",
		Value:    jwtToken,
		Path:     "/",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   3600,
	})

	// ------------------------------------------------------------
	// 5. Cleanup oauth_state cookie
	// ------------------------------------------------------------
	http.SetCookie(w, &http.Cookie{
		Name:     "oauth_state",
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})

	// ------------------------------------------------------------
	// 6. Redirect to frontend/dashboard
	// ------------------------------------------------------------
	http.Redirect(
		w,
		r,
		"/dashboard",
		http.StatusFound,
	)
}
