package api

import (
	authfunctions "creamchart-api/internal/auth/functions"
	"creamchart-api/internal/music/functions"
	"net/http"
)

func RegisterRoutes(mux *http.ServeMux, authStore *authfunctions.Store, eventStore *functions.MusicEventStore) {
	mux.HandleFunc("/api/v1/music/discover", HandleDiscoverMusic())
	mux.HandleFunc("/api/v1/music/feed", HandleMusicFeed(authStore, eventStore, nil))
	mux.HandleFunc("/api/v1/music/events", HandleMusicEvents(authStore, eventStore))
}
