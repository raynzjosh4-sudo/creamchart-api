package functions

import (
	"errors"
	"log"
	"strings"
	"time"
)

func (s *OTPStore) VerifyOTP(email string, purpose string, code string) error {
	normEmail := strings.ToLower(strings.TrimSpace(email))
	normPurpose := strings.ToLower(strings.TrimSpace(purpose))
	if normPurpose == "" {
		normPurpose = "signup"
	}

	if baseURL, apiKey, ok := supabaseOTPConfig(); ok {
		err := verifyOTPInSupabase(baseURL, apiKey, normEmail, normPurpose, code)
		if err == nil {
			return nil
		}
		if err.Error() == "invalid verification code" || err.Error() == "verification code has expired" {
			return err
		}
		log.Printf("[OTP] Supabase verify fallback: %v", err)
	}

	key := normPurpose + ":" + normEmail

	s.mu.Lock()
	defer s.mu.Unlock()

	rec, exists := s.records[key]
	if !exists {
		return errors.New("no verification code found for this email")
	}
	if time.Now().After(rec.ExpiresAt) {
		delete(s.records, key)
		return errors.New("verification code has expired")
	}
	if rec.Code != strings.TrimSpace(code) {
		return errors.New("invalid verification code")
	}

	rec.Verified = true
	s.records[key] = rec
	return nil
}
