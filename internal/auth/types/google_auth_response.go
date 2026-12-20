package types

type GoogleAuthResponse struct {
	AccessToken string     `json:"access_token"`
	TokenType   string     `json:"token_type"`
	IsNewUser   bool       `json:"is_new_user"`
	User        PublicUser `json:"user"`
}
