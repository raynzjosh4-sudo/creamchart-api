package api

import (
	authfunctions "creamchart-api/internal/auth/functions"
	"creamchart-api/internal/email/functions"
	"creamchart-api/internal/email/types"
	"encoding/json"
	"net/http"
	"strings"
)

func HandleVerifyOTP(store *functions.OTPStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			authfunctions.WriteError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		var req types.VerifyOTPRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			authfunctions.WriteError(w, http.StatusBadRequest, "invalid request body")
			return
		}

		email := strings.ToLower(strings.TrimSpace(req.Email))
		if email == "" || strings.TrimSpace(req.Code) == "" {
			authfunctions.WriteError(w, http.StatusBadRequest, "email and code are required")
			return
		}

		if err := store.VerifyOTP(email, req.Purpose, req.Code); err != nil {
			authfunctions.WriteError(w, http.StatusBadRequest, err.Error())
			return
		}

		authfunctions.WriteJSON(w, http.StatusOK, map[string]any{
			"verified": true,
		})
	}
}
