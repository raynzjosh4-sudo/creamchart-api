package functions

import (
	"creamchart-api/internal/email/types"
	"crypto/rand"
	"fmt"
	"log"
	"math/big"
	"strings"
	"time"
)

func (s *OTPStore) IssueOTP(email string, purpose string) (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return "", err
	}
	code := fmt.Sprintf("%06d", n.Int64())

	normEmail := strings.ToLower(strings.TrimSpace(email))
	normPurpose := strings.ToLower(strings.TrimSpace(purpose))
	if normPurpose == "" {
		normPurpose = "signup"
	}
	expiresAt := time.Now().Add(10 * time.Minute)
	key := normPurpose + ":" + normEmail

	s.mu.Lock()
	s.records[key] = types.OTPRecord{
		Email:     normEmail,
		Code:      code,
		Purpose:   normPurpose,
		ExpiresAt: expiresAt,
		Verified:  false,
	}
	s.mu.Unlock()

	if baseURL, apiKey, ok := supabaseOTPConfig(); ok {
		if err := saveOTPToSupabase(baseURL, apiKey, normEmail, normPurpose, code, expiresAt); err != nil {
			log.Printf("[OTP] Supabase save warning: %v", err)
		}
	}

	return code, nil
}
