package api

import (
	"creamchart-api/internal/auth/functions"
	"encoding/json"
	"net/http"
	"strings"
)

func HandleCheckUsername(store *functions.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			functions.WriteError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		var req struct {
			Username string `json:"username"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			functions.WriteError(w, http.StatusBadRequest, "invalid request body")
			return
		}
		uname := strings.ToLower(strings.TrimSpace(req.Username))
		if len(uname) < 3 {
			functions.WriteJSON(w, http.StatusOK, map[string]any{"available": false})
			return
		}
		functions.WriteJSON(w, http.StatusOK, map[string]any{"available": store.IsUsernameAvailable(uname)})
	}
}
