package functions

import (
	"bytes"
	"creamchart-api/internal/email/types"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

func saveOTPToSupabase(baseURL, apiKey, email, purpose, code string, expiresAt time.Time) error {
	row := types.SupabaseOTPRow{
		Email:     email,
		Purpose:   purpose,
		Code:      code,
		Verified:  false,
		ExpiresAt: expiresAt.UTC().Format(time.RFC3339),
	}
	raw, err := json.Marshal(row)
	if err != nil {
		return err
	}

	endpoint := baseURL + "/rest/v1/email_otps?on_conflict=email,purpose"
	req, err := http.NewRequest(http.MethodPost, endpoint, bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("apikey", apiKey)
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Prefer", "resolution=merge-duplicates")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("supabase save otp failed (%d): %s", resp.StatusCode, string(body))
	}
	return nil
}
