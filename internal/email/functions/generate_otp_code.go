package functions

import (
	"creamchart-api/internal/email/types"
	"crypto/rand"
	"fmt"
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
	key := normPurpose + ":" + normEmail

	s.mu.Lock()
	s.records[key] = types.OTPRecord{
		Email:     normEmail,
		Code:      code,
		Purpose:   normPurpose,
		ExpiresAt: time.Now().Add(10 * time.Minute),
		Verified:  false,
	}
	s.mu.Unlock()

	return code, nil
}
