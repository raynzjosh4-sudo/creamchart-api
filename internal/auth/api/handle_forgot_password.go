package api

import (
	"creamchart-api/internal/auth/functions"
	"encoding/json"
	"net/http"
)

func HandleForgotPassword() http.HandlerFunc {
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
		functions.WriteJSON(w, http.StatusOK, map[string]any{
			"ok":      true,
			"message": "If an account exists, password reset instructions have been queued.",
		})
	}
}
