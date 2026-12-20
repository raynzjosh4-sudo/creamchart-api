package api

import (
	"creamchart-api/internal/auth/functions"
	"creamchart-api/internal/auth/types"
	"encoding/json"
	"net/http"
	"strings"
)

func HandleLogin(store *functions.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			functions.WriteError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		var req types.LoginRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			functions.WriteError(w, http.StatusBadRequest, "invalid request body")
			return
		}

		identifier := strings.ToLower(strings.TrimSpace(req.Identifier))
		if identifier == "" || req.Password == "" {
			functions.WriteError(w, http.StatusBadRequest, "identifier and password are required")
			return
		}

		user, ok := store.Authenticate(identifier, req.Password)
		if !ok {
			functions.WriteError(w, http.StatusUnauthorized, "Invalid email, username, or password")
			return
		}

		token, err := store.IssueToken(user.ID)
		if err != nil {
			functions.WriteError(w, http.StatusInternalServerError, "failed to issue token")
			return
		}

		functions.WriteJSON(w, http.StatusOK, types.AuthResponse{
			AccessToken: token,
			TokenType:   "Bearer",
			User:        user.ToPublic(),
		})
	}
}
