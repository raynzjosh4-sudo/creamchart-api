package api

import (
	"creamchart-api/internal/auth/functions"
	emailfunctions "creamchart-api/internal/email/functions"
	"net/http"
)

func RegisterRoutes(mux *http.ServeMux, store *functions.Store, otpStore *emailfunctions.OTPStore) {
	mux.HandleFunc("/api/v1/auth/signup", HandleSignUp(store))
	mux.HandleFunc("/api/v1/auth/login", HandleLogin(store))
	mux.HandleFunc("/api/v1/auth/google", HandleGoogleLogin(store, nil))
	mux.HandleFunc("/api/v1/auth/check-username", HandleCheckUsername(store))
	mux.HandleFunc("/api/v1/auth/forgot-password", HandleForgotPassword(store, otpStore))
	mux.HandleFunc("/api/v1/auth/me", HandleMe(store))
}
