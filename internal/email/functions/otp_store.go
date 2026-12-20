package functions

import (
	"creamchart-api/internal/email/types"
	"sync"
)

type OTPStore struct {
	mu      sync.RWMutex
	records map[string]types.OTPRecord
}

func NewOTPStore() *OTPStore {
	return &OTPStore{
		records: make(map[string]types.OTPRecord),
	}
}
