package functions

import (
	"os"
	"strings"
)

func supabaseOTPConfig() (string, string, bool) {
	baseURL := strings.TrimRight(strings.TrimSpace(os.Getenv("SUPABASE_URL")), "/")
	key := strings.TrimSpace(os.Getenv("SUPABASE_SERVICE_ROLE_KEY"))
	if key == "" {
		key = strings.TrimSpace(os.Getenv("SUPABASE_ANON_KEY"))
	}
	if baseURL == "" || key == "" || !strings.HasPrefix(baseURL, "http") {
		return "", "", false
	}
	return baseURL, key, true
}
