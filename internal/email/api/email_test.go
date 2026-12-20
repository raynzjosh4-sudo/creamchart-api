package api

import (
	"bytes"
	"creamchart-api/internal/email/functions"
	"creamchart-api/internal/email/types"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSendAndVerifyOTPAndPreviewTemplates(t *testing.T) {
	store := functions.NewOTPStore()
	var captured types.EmailMessage
	mockSender := func(msg types.EmailMessage) error {
		captured = msg
		return nil
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/auth/email/send-otp", HandleSendOTP(store, mockSender))
	mux.HandleFunc("/api/v1/auth/email/verify-otp", HandleVerifyOTP(store))
	mux.HandleFunc("/api/v1/email/preview", HandlePreviewTemplate())

	// 1. Send OTP
	body, _ := json.Marshal(map[string]string{
		"email":   "user@crimchart.com",
		"purpose": "signup",
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/email/send-otp", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(captured.HTMLBody, "creamchart") ||
		!strings.Contains(captured.HTMLBody, "#FACD11") ||
		!strings.Contains(captured.HTMLBody, "Gemini_Generated_Image_69057b7ff994ed71.jpeg") {
		t.Fatalf("expected branded pro HTML email template with hero banner")
	}

	// Extract 6-digit code from subject "<CODE> is your creamchart verification code"
	parts := strings.Fields(captured.Subject)
	if len(parts) == 0 || len(parts[0]) != 6 {
		t.Fatalf("unexpected subject: %q", captured.Subject)
	}
	code := parts[0]

	// 2. Verify OTP
	verifyBody, _ := json.Marshal(map[string]string{
		"email":   "user@crimchart.com",
		"purpose": "signup",
		"code":    code,
	})
	reqV := httptest.NewRequest(http.MethodPost, "/api/v1/auth/email/verify-otp", bytes.NewReader(verifyBody))
	recV := httptest.NewRecorder()
	mux.ServeHTTP(recV, reqV)
	if recV.Code != http.StatusOK {
		t.Fatalf("expected 200 verify, got %d: %s", recV.Code, recV.Body.String())
	}

	// 3. Preview welcome template
	reqP := httptest.NewRequest(http.MethodGet, "/api/v1/email/preview?type=welcome", nil)
	recP := httptest.NewRecorder()
	mux.ServeHTTP(recP, reqP)
	if recP.Code != http.StatusOK || !strings.Contains(recP.Body.String(), "Digital Music Vault") {
		t.Fatalf("expected welcome preview HTML, got %d", recP.Code)
	}
}
