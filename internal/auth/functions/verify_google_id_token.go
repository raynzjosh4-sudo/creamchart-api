package functions

import (
	"creamchart-api/internal/auth/types"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"
)

func VerifyGoogleIDToken(idToken string, expectedClientID string) (types.GoogleTokenInfo, error) {
	token := strings.TrimSpace(idToken)
	if token == "" {
		return types.GoogleTokenInfo{}, errors.New("id_token is required")
	}

	endpoint := "https://oauth2.googleapis.com/tokeninfo?id_token=" + url.QueryEscape(token)
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(endpoint)
	if err != nil {
		return types.GoogleTokenInfo{}, errors.New("failed to verify Google token")
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return types.GoogleTokenInfo{}, errors.New("invalid Google ID token")
	}

	var info types.GoogleTokenInfo
	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
		return types.GoogleTokenInfo{}, errors.New("invalid Google token payload")
	}

	if info.Sub == "" || info.Email == "" {
		return types.GoogleTokenInfo{}, errors.New("Google token missing required claims")
	}
	if strings.ToLower(info.EmailVerified) != "true" {
		return types.GoogleTokenInfo{}, errors.New("Google email is not verified")
	}
	if expectedClientID != "" && info.Aud != expectedClientID {
		return types.GoogleTokenInfo{}, errors.New("Google token audience mismatch")
	}

	return info, nil
}
