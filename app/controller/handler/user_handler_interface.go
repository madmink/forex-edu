package handler

import "net/http"

type UserHandler interface {
	UserRegistration(w http.ResponseWriter, r *http.Request)
	GoogleCallback(w http.ResponseWriter, r *http.Request)
}
