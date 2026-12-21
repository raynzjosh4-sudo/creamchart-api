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

func FetchPublicMusicByArtist(limit int) ([]types.GuestArtistRow, error) {
	baseURL := strings.TrimRight(strings.TrimSpace(os.Getenv("SUPABASE_URL")), "/")
	apiKey := strings.TrimSpace(os.Getenv("SUPABASE_SERVICE_ROLE_KEY"))
	if apiKey == "" {
		apiKey = strings.TrimSpace(os.Getenv("SUPABASE_ANON_KEY"))
	}
	if baseURL == "" || apiKey == "" {
		return []types.GuestArtistRow{}, nil
	}

	payload, _ := json.Marshal(map[string]any{"p_limit": limit})
	endpoint := baseURL + "/rest/v1/rpc/get_public_music_by_artist"
	req, err := http.NewRequest(http.MethodPost, endpoint, bytes.NewReader(payload))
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
		return nil, fmt.Errorf("supabase music rpc failed (%d): %s", resp.StatusCode, string(body))
	}

	var rows []types.GuestArtistRow
	if err := json.NewDecoder(resp.Body).Decode(&rows); err != nil {
		return nil, err
	}
	return rows, nil
}
