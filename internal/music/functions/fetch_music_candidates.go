package functions

import (
	"bytes"
	"creamchart-api/internal/music/types"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

type rawFeedRow struct {
	SourceTable string         `json:"source_table"`
	PostData    map[string]any `json:"post_data"`
	Author      map[string]any `json:"author"`
}

func FetchMusicCandidates(limit int, offset int, category string, search string) ([]types.MusicTrackItem, error) {
	baseURL := strings.TrimRight(strings.TrimSpace(os.Getenv("SUPABASE_URL")), "/")
	apiKey := strings.TrimSpace(os.Getenv("SUPABASE_SERVICE_ROLE_KEY"))
	if apiKey == "" {
		apiKey = strings.TrimSpace(os.Getenv("SUPABASE_ANON_KEY"))
	}
	if baseURL == "" || apiKey == "" {
		return []types.MusicTrackItem{}, nil
	}

	rpcName := "get_music_feed"
	params := map[string]any{
		"p_limit":  limit,
		"p_offset": offset,
	}
	if category != "" && !strings.EqualFold(category, "All") {
		params["p_category"] = category
	}
	if strings.TrimSpace(search) != "" {
		rpcName = "search_music_feed"
		params["p_search_query"] = strings.TrimSpace(search)
	}

	payload, _ := json.Marshal(params)
	req, err := http.NewRequest(http.MethodPost, baseURL+"/rest/v1/rpc/"+rpcName, bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("apikey", apiKey)
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return nil, fmt.Errorf("supabase %s failed (%d): %s", rpcName, resp.StatusCode, string(body))
	}

	var rawRows []rawFeedRow
	if err := json.NewDecoder(resp.Body).Decode(&rawRows); err != nil {
		return nil, err
	}

	tracks := make([]types.MusicTrackItem, 0, len(rawRows))
	for _, r := range rawRows {
		tracks = append(tracks, mapRawFeedRow(r))
	}
	return tracks, nil
}

func mapRawFeedRow(r rawFeedRow) types.MusicTrackItem {
	pd := r.PostData
	ad := r.Author
	meta, _ := pd["metadata"].(map[string]any)

	cover := firstNonEmpty(
		strVal(meta["coverUrl"]),
		strVal(pd["cover_url"]),
		strVal(pd["thumbnail_url"]),
		firstStringSlice(pd["thumbnail_urls"]),
		firstStringSlice(pd["image_urls"]),
		strVal(pd["image_url"]),
		strVal(ad["profile_image_url"]),
	)

	title := firstNonEmpty(
		strVal(meta["title"]),
		strVal(pd["title"]),
		strVal(pd["caption"]),
		"Unknown Title",
	)
	artist := firstNonEmpty(
		strVal(meta["artist"]),
		strVal(pd["artist"]),
		strVal(ad["display_name"]),
		"Unknown Artist",
	)

	return types.MusicTrackItem{
		ID:             strVal(pd["id"]),
		Title:          title,
		Artist:         artist,
		CoverURL:       cover,
		AudioURL:       firstNonEmpty(strVal(pd["audio_url"]), strVal(pd["media_url"])),
		Category:       strVal(pd["category"]),
		LikesCount:     firstInt(pd["likes_count"], pd["likes"]),
		CommentsCount:  firstInt(pd["comments_count"], pd["comments"]),
		ViewsCount:     firstInt(pd["views_count"], pd["views"]),
		DownloadsCount: intVal(pd["downloads_count"]),
		Lyrics:         firstNonEmpty(strVal(meta["lyrics"]), strVal(pd["lyrics"])),
		SourceTable:    firstNonEmpty(r.SourceTable, "posts"),
		Caption:        strVal(pd["caption"]),
		CreatedAt:      firstNonEmpty(strVal(pd["created_at"]), strVal(pd["time"]), time.Now().UTC().Format(time.RFC3339)),
		Owner: types.MusicTrackOwner{
			ID:         strVal(ad["id"]),
			Name:       firstNonEmpty(strVal(ad["display_name"]), "Unknown Artist"),
			AvatarURL:  strVal(ad["profile_image_url"]),
			CrownTitle: strVal(ad["crown_title"]),
		},
	}
}

func strVal(v any) string {
	s, ok := v.(string)
	if !ok {
		return ""
	}
	return s
}

func intVal(v any) int {
	switch n := v.(type) {
	case float64:
		return int(n)
	case int:
		return n
	default:
		return 0
	}
}

func firstInt(vals ...any) int {
	for _, v := range vals {
		if n := intVal(v); n > 0 {
			return n
		}
	}
	return 0
}

func firstStringSlice(v any) string {
	arr, ok := v.([]any)
	if !ok || len(arr) == 0 {
		return ""
	}
	return strVal(arr[0])
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}
