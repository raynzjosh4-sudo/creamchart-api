package api

import (
	"creamchart-api/internal/auth/functions"
	"creamchart-api/internal/auth/types"
	emailfunctions "creamchart-api/internal/email/functions"
	"encoding/json"
	"net/http"
	"strings"
)

func HandleSignUp(store *functions.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			functions.WriteError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		var req types.SignUpRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			functions.WriteError(w, http.StatusBadRequest, "invalid request body")
			return
		}

		email := strings.ToLower(strings.TrimSpace(req.Email))
		username := strings.TrimSpace(req.Username)
		if email == "" || !strings.Contains(email, "@") {
			functions.WriteError(w, http.StatusBadRequest, "valid email is required")
			return
		}
		if len(req.Password) < 6 {
			functions.WriteError(w, http.StatusBadRequest, "password must be at least 6 characters")
			return
		}
		if username == "" {
			username = strings.Split(email, "@")[0]
		}

		user, err := store.CreateUser(email, username, req.Password, req.CountryCode, req.CountryName, req.MusicCategory)
		if err != nil {
			functions.WriteError(w, http.StatusConflict, err.Error())
			return
		}

		token, err := store.IssueToken(user.ID)
		if err != nil {
			functions.WriteError(w, http.StatusInternalServerError, "failed to issue token")
			return
		}

		go func(emailAddr, uname string) {
			_ = emailfunctions.SendEmail(emailfunctions.RenderWelcomeEmail(emailAddr, uname))
		}(user.Email, user.Username)

		functions.WriteJSON(w, http.StatusCreated, types.AuthResponse{
			AccessToken: token,
			TokenType:   "Bearer",
			User:        user.ToPublic(),
		})
	}
}
