package api

import (
	"creamchart-api/internal/auth/functions"
	emailfunctions "creamchart-api/internal/email/functions"
	"encoding/json"
	"net/http"
	"strings"
)

func HandleForgotPassword(store *functions.Store, otpStore *emailfunctions.OTPStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			functions.WriteError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		var req struct {
			Identifier string `json:"identifier"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			functions.WriteError(w, http.StatusBadRequest, "invalid request body")
			return
		}

		identifier := strings.TrimSpace(req.Identifier)
		if identifier == "" {
			functions.WriteError(w, http.StatusBadRequest, "identifier is required")
			return
		}

		if store != nil && otpStore != nil {
			if user, ok := store.FindUserByIdentifier(identifier); ok && user.Email != "" {
				if code, err := otpStore.IssueOTP(user.Email, "reset"); err == nil {
					go func(emailAddr, resetCode string) {
						_ = emailfunctions.SendEmail(emailfunctions.RenderPasswordResetEmail(emailAddr, resetCode))
					}(user.Email, code)
				}
			}
		}

		functions.WriteJSON(w, http.StatusOK, map[string]any{
			"ok":      true,
			"message": "If an account exists, password reset instructions have been sent.",
		})
	}
}
