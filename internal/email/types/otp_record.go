package types

import "time"

type OTPRecord struct {
	Email     string
	Code      string
	Purpose   string
	ExpiresAt time.Time
	Verified  bool
}
