package api

import (
	authfunctions "creamchart-api/internal/auth/functions"
	"creamchart-api/internal/music/functions"
	"creamchart-api/internal/music/types"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestPersonalizedMusicFeedRanking(t *testing.T) {
	authStore := authfunctions.NewStore("test-secret", "")
	user, err := authStore.CreateUser("fan@creamchart.com", "fan1", "secret123", "UG", "Uganda", "Afrobeats")
	if err != nil {
		t.Fatalf("create user: %v", err)
	}
	token, _ := authStore.IssueToken(user.ID)

	eventStore := functions.NewMusicEventStore()
	eventStore.Record(user.ID, "t_seen", "play")

	now := time.Now().UTC().Format(time.RFC3339)
	mockFetcher := func(limit, offset int, category, search string) ([]types.MusicTrackItem, error) {
		return []types.MusicTrackItem{
			{ID: "t_seen", Title: "Already Played", Category: "Afrobeats", LikesCount: 5, CreatedAt: now, Owner: types.MusicTrackOwner{ID: "a1", Name: "Artist 1"}},
			{ID: "t_other", Title: "Other Genre", Category: "Rock", LikesCount: 1, CreatedAt: now, Owner: types.MusicTrackOwner{ID: "a2", Name: "Artist 2"}},
			{ID: "t_match", Title: "Afrobeats Hit", Category: "Afrobeats", LikesCount: 5, CreatedAt: now, Owner: types.MusicTrackOwner{ID: "a3", Name: "Artist 3"}},
		}, nil
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/music/feed", HandleMusicFeed(authStore, eventStore, mockFetcher))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/music/feed?limit=10", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var res struct {
		Tracks []types.MusicTrackItem `json:"tracks"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(res.Tracks) != 3 {
		t.Fatalf("expected 3 tracks, got %d", len(res.Tracks))
	}
	if res.Tracks[0].ID != "t_match" {
		t.Fatalf("expected preferred genre unseen track 't_match' first, got %s", res.Tracks[0].ID)
	}
	if res.Tracks[len(res.Tracks)-1].ID != "t_seen" {
		t.Fatalf("expected seen track 't_seen' penalized last, got %s", res.Tracks[len(res.Tracks)-1].ID)
	}
}
