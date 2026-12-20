package api

import (
	"creamchart-api/internal/email/functions"
	"net/http"
)

func RegisterRoutes(mux *http.ServeMux, store *functions.OTPStore) {
	mux.HandleFunc("/api/v1/auth/email/send-otp", HandleSendOTP(store, nil))
	mux.HandleFunc("/api/v1/auth/email/verify-otp", HandleVerifyOTP(store))
	mux.HandleFunc("/api/v1/email/preview", HandlePreviewTemplate())
}
