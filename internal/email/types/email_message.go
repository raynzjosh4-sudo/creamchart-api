package types

type EmailMessage struct {
	To       string
	Subject  string
	HTMLBody string
	TextBody string
}
