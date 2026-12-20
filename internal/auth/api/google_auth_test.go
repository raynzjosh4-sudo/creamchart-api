package api

import (
	"bytes"
	"creamchart-api/internal/auth/functions"
	"creamchart-api/internal/auth/types"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGoogleLoginFlow(t *testing.T) {
	store := functions.NewStore("test-secret", "")
	mockVerifier := func(idToken string, expectedClientID string) (types.GoogleTokenInfo, error) {
		if idToken != "valid-google-token" {
			return types.GoogleTokenInfo{}, errors.New("invalid Google ID token")
		}
		return types.GoogleTokenInfo{
			Sub:           "google-sub-123",
			Email:         "googleuser@creamchart.com",
			EmailVerified: "true",
			Name:          "Google Artist",
			Picture:       "https://example.com/avatar.png",
		}, nil
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/auth/google", HandleGoogleLogin(store, mockVerifier))

	// 1. First Google login creates user (is_new_user = true)
	body, _ := json.Marshal(map[string]string{"id_token": "valid-google-token"})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/google", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var firstRes types.GoogleAuthResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &firstRes); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if !firstRes.IsNewUser || firstRes.AccessToken == "" || firstRes.User.Email != "googleuser@creamchart.com" {
		t.Fatalf("unexpected first google login response: %+v", firstRes)
	}

	// 2. Second Google login returns existing user (is_new_user = false)
	req2 := httptest.NewRequest(http.MethodPost, "/api/v1/auth/google", bytes.NewReader(body))
	rec2 := httptest.NewRecorder()
	mux.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusOK {
		t.Fatalf("expected 200 on repeat login, got %d", rec2.Code)
	}
	var secondRes types.GoogleAuthResponse
	_ = json.Unmarshal(rec2.Body.Bytes(), &secondRes)
	if secondRes.IsNewUser || secondRes.User.ID != firstRes.User.ID {
		t.Fatalf("expected returning user %s, got %+v", firstRes.User.ID, secondRes)
	}

	// 3. Invalid token rejected
	badBody, _ := json.Marshal(map[string]string{"id_token": "bad-token"})
	reqBad := httptest.NewRequest(http.MethodPost, "/api/v1/auth/google", bytes.NewReader(badBody))
	recBad := httptest.NewRecorder()
	mux.ServeHTTP(recBad, reqBad)
	if recBad.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for bad token, got %d", recBad.Code)
	}
}
