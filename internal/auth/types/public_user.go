package types

type PublicUser struct {
	ID            string `json:"id"`
	Email         string `json:"email"`
	Username      string `json:"username"`
	DisplayName   string `json:"display_name"`
	CountryCode   string `json:"country_code,omitempty"`
	CountryName   string `json:"country_name,omitempty"`
	MusicCategory string `json:"music_category,omitempty"`
	AvatarURL     string `json:"avatar_url,omitempty"`
	CreatedAt     string `json:"created_at"`
}
