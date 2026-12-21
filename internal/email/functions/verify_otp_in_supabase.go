package functions

import (
	"bytes"
	"creamchart-api/internal/email/types"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

func verifyOTPInSupabase(baseURL, apiKey, email, purpose, code string) error {
	queryURL := fmt.Sprintf(
		"%s/rest/v1/email_otps?email=eq.%s&purpose=eq.%s&select=id,email,purpose,code,verified,expires_at&limit=1",
		baseURL,
		url.QueryEscape(email),
		url.QueryEscape(purpose),
	)
	req, err := http.NewRequest(http.MethodGet, queryURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("apikey", apiKey)
	req.Header.Set("Authorization", "Bearer "+apiKey)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("supabase verify otp query failed (%d): %s", resp.StatusCode, string(body))
	}

	var rows []types.SupabaseOTPRow
	if err := json.NewDecoder(resp.Body).Decode(&rows); err != nil {
		return err
	}
	if len(rows) == 0 {
		return errors.New("no verification code found for this email")
	}

	rec := rows[0]
	expiresAt, err := time.Parse(time.RFC3339, rec.ExpiresAt)
	if err == nil && time.Now().After(expiresAt) {
		return errors.New("verification code has expired")
	}
	if rec.Code != strings.TrimSpace(code) {
		return errors.New("invalid verification code")
	}

	patchURL := fmt.Sprintf(
		"%s/rest/v1/email_otps?email=eq.%s&purpose=eq.%s",
		baseURL,
		url.QueryEscape(email),
		url.QueryEscape(purpose),
	)
	patchBody, _ := json.Marshal(map[string]any{"verified": true})
	patchReq, err := http.NewRequest(http.MethodPatch, patchURL, bytes.NewReader(patchBody))
	if err != nil {
		return err
	}
	patchReq.Header.Set("apikey", apiKey)
	patchReq.Header.Set("Authorization", "Bearer "+apiKey)
	patchReq.Header.Set("Content-Type", "application/json")

	patchResp, err := client.Do(patchReq)
	if err != nil {
		return err
	}
	defer patchResp.Body.Close()
	return nil
}
