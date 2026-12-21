package api

import (
	authfunctions "creamchart-api/internal/auth/functions"
	"creamchart-api/internal/music/functions"
	"net/http"
	"strconv"
)

func HandleDiscoverMusic() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			authfunctions.WriteError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}

		limit := 80
		if raw := r.URL.Query().Get("limit"); raw != "" {
			if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 && parsed <= 200 {
				limit = parsed
			}
		}

		artists, err := functions.FetchPublicMusicByArtist(limit)
		if err != nil {
			authfunctions.WriteError(w, http.StatusBadGateway, err.Error())
			return
		}

		authfunctions.WriteJSON(w, http.StatusOK, map[string]any{
			"artists": artists,
		})
	}
}
