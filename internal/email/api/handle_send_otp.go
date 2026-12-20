package api

import (
	authfunctions "creamchart-api/internal/auth/functions"
	"creamchart-api/internal/email/functions"
	"creamchart-api/internal/email/types"
	"encoding/json"
	"net/http"
	"strings"
)

type EmailSender func(msg types.EmailMessage) error

func HandleSendOTP(store *functions.OTPStore, sender EmailSender) http.HandlerFunc {
	if sender == nil {
		sender = functions.SendEmail
	}

	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			authfunctions.WriteError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		var req types.SendOTPRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			authfunctions.WriteError(w, http.StatusBadRequest, "invalid request body")
			return
		}

		email := strings.ToLower(strings.TrimSpace(req.Email))
		if email == "" || !strings.Contains(email, "@") {
			authfunctions.WriteError(w, http.StatusBadRequest, "valid email is required")
			return
		}

		purpose := strings.ToLower(strings.TrimSpace(req.Purpose))
		if purpose == "" {
			purpose = "signup"
		}

		code, err := store.IssueOTP(email, purpose)
		if err != nil {
			authfunctions.WriteError(w, http.StatusInternalServerError, "failed to generate code")
			return
		}

		var msg types.EmailMessage
		if purpose == "reset" {
			msg = functions.RenderPasswordResetEmail(email, code)
		} else {
			msg = functions.RenderOTPEmail(email, code, purpose)
		}

		if err := sender(msg); err != nil {
			authfunctions.WriteError(w, http.StatusBadGateway, "failed to send verification email")
			return
		}

		authfunctions.WriteJSON(w, http.StatusOK, map[string]any{
			"ok":      true,
			"message": "Verification code sent",
		})
	}
}
