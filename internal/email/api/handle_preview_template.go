package api

import (
	"creamchart-api/internal/email/functions"
	"creamchart-api/internal/email/types"
	"net/http"
)

func HandlePreviewTemplate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}

		kind := r.URL.Query().Get("type")
		var msg types.EmailMessage
		switch kind {
		case "welcome":
			msg = functions.RenderWelcomeEmail("artist@crimchart.com", "Jazzmin")
		case "reset":
			msg = functions.RenderPasswordResetEmail("artist@crimchart.com", "482910")
		case "login":
			msg = functions.RenderOTPEmail("artist@crimchart.com", "482910", "login")
		default:
			msg = functions.RenderOTPEmail("artist@crimchart.com", "482910", "signup")
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(msg.HTMLBody))
	}
}
