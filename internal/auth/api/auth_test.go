package api

import (
	"bytes"
	"creamchart-api/internal/auth/functions"
	"creamchart-api/internal/auth/types"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSignUpLoginAndMeFlow(t *testing.T) {
	store := functions.NewStore("test-secret", "")
	mux := http.NewServeMux()
	RegisterRoutes(mux, store, nil)

	// 1. Sign up
	signUpBody, _ := json.Marshal(map[string]string{
		"email":          "ray@creamchart.com",
		"password":       "secret123",
		"username":       "raynz",
		"country_code":   "UG",
		"country_name":   "Uganda",
		"music_category": "Afrobeats",
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/signup", bytes.NewReader(signUpBody))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", rec.Code, rec.Body.String())
	}

	var authRes types.AuthResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &authRes); err != nil {
		t.Fatalf("unmarshal signup: %v", err)
	}
	if authRes.AccessToken == "" || authRes.User.Username != "raynz" {
		t.Fatalf("unexpected signup response: %+v", authRes)
	}

	// 2. Duplicate username rejected
	reqDup := httptest.NewRequest(http.MethodPost, "/api/v1/auth/signup", bytes.NewReader(signUpBody))
	recDup := httptest.NewRecorder()
	mux.ServeHTTP(recDup, reqDup)
	if recDup.Code != http.StatusConflict {
		t.Fatalf("expected 409 for duplicate user, got %d", recDup.Code)
	}

	// 3. Login by username
	loginBody, _ := json.Marshal(map[string]string{
		"identifier": "raynz",
		"password":   "secret123",
	})
	reqLogin := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(loginBody))
	recLogin := httptest.NewRecorder()
	mux.ServeHTTP(recLogin, reqLogin)
	if recLogin.Code != http.StatusOK {
		t.Fatalf("expected 200 on login, got %d: %s", recLogin.Code, recLogin.Body.String())
	}

	// 4. Wrong password rejected
	badLoginBody, _ := json.Marshal(map[string]string{
		"identifier": "raynz",
		"password":   "wrongpass",
	})
	reqBad := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(badLoginBody))
	recBad := httptest.NewRecorder()
	mux.ServeHTTP(recBad, reqBad)
	if recBad.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 on bad password, got %d", recBad.Code)
	}

	// 5. /me with Bearer token
	reqMe := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	reqMe.Header.Set("Authorization", "Bearer "+authRes.AccessToken)
	recMe := httptest.NewRecorder()
	mux.ServeHTTP(recMe, reqMe)
	if recMe.Code != http.StatusOK {
		t.Fatalf("expected 200 on /me, got %d: %s", recMe.Code, recMe.Body.String())
	}
}
