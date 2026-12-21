package api

import (
	authfunctions "creamchart-api/internal/auth/functions"
	"creamchart-api/internal/music/functions"
	"creamchart-api/internal/music/types"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type MusicCandidateFetcher func(limit int, offset int, category string, search string) ([]types.MusicTrackItem, error)

func HandleMusicFeed(authStore *authfunctions.Store, eventStore *functions.MusicEventStore, fetcher MusicCandidateFetcher) http.HandlerFunc {
	if fetcher == nil {
		fetcher = functions.FetchMusicCandidates
	}

	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			authfunctions.WriteError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}

		limit := 10
		if raw := r.URL.Query().Get("limit"); raw != "" {
			if n, err := strconv.Atoi(raw); err == nil && n > 0 && n <= 50 {
				limit = n
			}
		}
		offset := 0
		if raw := r.URL.Query().Get("offset"); raw != "" {
			if n, err := strconv.Atoi(raw); err == nil && n >= 0 {
				offset = n
			}
		}
		category := strings.TrimSpace(r.URL.Query().Get("category"))
		search := strings.TrimSpace(r.URL.Query().Get("search"))
		mode := strings.TrimSpace(r.URL.Query().Get("mode"))
		if mode == "" {
			mode = "for_you"
		}

		var userID, preferredCategory string
		authHeader := r.Header.Get("Authorization")
		if strings.HasPrefix(authHeader, "Bearer ") && authStore != nil {
			token := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
			if uid, err := authStore.VerifyToken(token); err == nil {
				userID = uid
				if user, ok := authStore.GetUserByID(uid); ok {
					preferredCategory = user.MusicCategory
				}
			}
		}

		candidateLimit := limit * 3
		if candidateLimit < 30 {
			candidateLimit = 30
		}
		candidates, err := fetcher(candidateLimit, offset, category, search)
		if err != nil {
			authfunctions.WriteError(w, http.StatusBadGateway, err.Error())
			return
		}

		var signals types.UserMusicSignals
		if eventStore != nil {
			signals = eventStore.GetSignals(userID, preferredCategory)
		} else {
			signals = types.UserMusicSignals{
				UserID:            userID,
				PreferredCategory: preferredCategory,
				FollowedAuthorIDs: map[string]bool{},
				SeenTrackIDs:      map[string]bool{},
				LikedTrackIDs:     map[string]bool{},
			}
		}

		ranked := functions.RankMusicFeed(candidates, signals, mode, time.Now().UTC())
		if len(ranked) > limit {
			ranked = ranked[:limit]
		}

		authfunctions.WriteJSON(w, http.StatusOK, map[string]any{
			"tracks":      ranked,
			"next_offset": offset + len(ranked),
			"has_more":    len(candidates) >= limit,
			"mode":        mode,
		})
	}
}
