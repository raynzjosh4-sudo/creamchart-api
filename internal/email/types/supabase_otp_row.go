package types

type SupabaseOTPRow struct {
	ID        string `json:"id,omitempty"`
	Email     string `json:"email"`
	Purpose   string `json:"purpose"`
	Code      string `json:"code"`
	Verified  bool   `json:"verified"`
	ExpiresAt string `json:"expires_at"`
}
