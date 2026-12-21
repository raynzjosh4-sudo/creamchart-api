package api

import "net/http"

func RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/v1/music/discover", HandleDiscoverMusic())
}
