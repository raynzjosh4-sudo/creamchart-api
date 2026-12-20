package types

type User struct {
	ID            string `json:"id"`
	Email         string `json:"email"`
	Username      string `json:"username"`
	DisplayName   string `json:"display_name"`
	CountryCode   string `json:"country_code,omitempty"`
	CountryName   string `json:"country_name,omitempty"`
	MusicCategory string `json:"music_category,omitempty"`
	AvatarURL     string `json:"avatar_url,omitempty"`
	GoogleSub     string `json:"google_sub,omitempty"`
	CreatedAt     string `json:"created_at"`
	PasswordHash  string `json:"password_hash,omitempty"`
	PasswordSalt  string `json:"password_salt,omitempty"`
}

func (u User) ToPublic() PublicUser {
	return PublicUser{
		ID:            u.ID,
		Email:         u.Email,
		Username:      u.Username,
		DisplayName:   u.DisplayName,
		CountryCode:   u.CountryCode,
		CountryName:   u.CountryName,
		MusicCategory: u.MusicCategory,
		AvatarURL:     u.AvatarURL,
		CreatedAt:     u.CreatedAt,
	}
}
