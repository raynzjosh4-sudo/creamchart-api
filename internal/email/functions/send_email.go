package functions

import (
	"bytes"
	"creamchart-api/internal/email/types"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/smtp"
	"os"
	"time"
)

func SendEmail(msg types.EmailMessage) error {
	from := os.Getenv("EMAIL_FROM")
	if from == "" {
		from = "creamchart <no-reply@alphacloudes.com>"
	}

	if resendKey := os.Getenv("RESEND_API_KEY"); resendKey != "" {
		payload := map[string]any{
			"from":     from,
			"reply_to": "no-reply@alphacloudes.com",
			"to":       []string{msg.To},
			"subject":  msg.Subject,
			"html":     msg.HTMLBody,
			"text":     msg.TextBody,
			"headers": map[string]string{
				"X-Entity-Ref-ID": fmt.Sprintf("creamchart-%d", time.Now().UnixNano()),
			},
		}
		raw, _ := json.Marshal(payload)
		req, err := http.NewRequest(http.MethodPost, "https://api.resend.com/emails", bytes.NewReader(raw))
		if err != nil {
			return err
		}
		req.Header.Set("Authorization", "Bearer "+resendKey)
		req.Header.Set("Content-Type", "application/json")
		client := &http.Client{Timeout: 10 * time.Second}
		resp, err := client.Do(req)
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			errBody, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
			return fmt.Errorf("resend API error (%d): %s", resp.StatusCode, string(errBody))
		}
		return nil
	}

	smtpHost := os.Getenv("SMTP_HOST")
	smtpPort := os.Getenv("SMTP_PORT")
	smtpUser := os.Getenv("SMTP_USER")
	smtpPass := os.Getenv("SMTP_PASS")
	if smtpHost != "" && smtpUser != "" && smtpPass != "" {
		if smtpPort == "" {
			smtpPort = "587"
		}
		addr := smtpHost + ":" + smtpPort
		headers := fmt.Sprintf(
			"From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/html; charset=\"UTF-8\"\r\n\r\n%s",
			from, msg.To, msg.Subject, msg.HTMLBody,
		)
		auth := smtp.PlainAuth("", smtpUser, smtpPass, smtpHost)
		return smtp.SendMail(addr, auth, smtpUser, []string{msg.To}, []byte(headers))
	}

	log.Printf("[EMAIL DEV PREVIEW] From=%s To=%s Subject=%q (configure RESEND_API_KEY or SMTP_* to deliver)", from, msg.To, msg.Subject)
	if os.Getenv("EMAIL_STRICT") == "true" {
		return errors.New("email provider not configured")
	}
	return nil
}
