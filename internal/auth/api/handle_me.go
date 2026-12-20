package api

import (
	"creamchart-api/internal/auth/functions"
	"net/http"
	"strings"
)

func HandleMe(store *functions.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			functions.WriteError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		authHeader := r.Header.Get("Authorization")
		if !strings.HasPrefix(authHeader, "Bearer ") {
			functions.WriteError(w, http.StatusUnauthorized, "missing bearer token")
			return
		}
		token := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
		userID, err := store.VerifyToken(token)
		if err != nil {
			functions.WriteError(w, http.StatusUnauthorized, err.Error())
			return
		}
		user, exists := store.GetUserByID(userID)
		if !exists {
			functions.WriteError(w, http.StatusUnauthorized, "user not found")
			return
		}
		functions.WriteJSON(w, http.StatusOK, map[string]any{"user": user.ToPublic()})
	}
}
