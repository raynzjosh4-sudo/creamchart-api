package api

import (
	authfunctions "creamchart-api/internal/auth/functions"
	"creamchart-api/internal/music/functions"
	"creamchart-api/internal/music/types"
	"encoding/json"
	"net/http"
	"strings"
)

func HandleMusicEvents(authStore *authfunctions.Store, eventStore *functions.MusicEventStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			authfunctions.WriteError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}

		var req types.MusicEventRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			authfunctions.WriteError(w, http.StatusBadRequest, "invalid request body")
			return
		}
		if strings.TrimSpace(req.TrackID) == "" {
			authfunctions.WriteError(w, http.StatusBadRequest, "track_id is required")
			return
		}

		userID := ""
		authHeader := r.Header.Get("Authorization")
		if strings.HasPrefix(authHeader, "Bearer ") && authStore != nil {
			token := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
			if uid, err := authStore.VerifyToken(token); err == nil {
				userID = uid
			}
		}

		if eventStore != nil && userID != "" {
			eventStore.Record(userID, req.TrackID, strings.ToLower(strings.TrimSpace(req.Event)))
		}

		authfunctions.WriteJSON(w, http.StatusOK, map[string]any{"ok": true})
	}
}
