package types

type SignUpRequest struct {
	Email         string `json:"email"`
	Password      string `json:"password"`
	Username      string `json:"username"`
	CountryCode   string `json:"country_code"`
	CountryName   string `json:"country_name"`
	MusicCategory string `json:"music_category"`
}
