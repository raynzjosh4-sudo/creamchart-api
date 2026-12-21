package types

type MusicTrackOwner struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	AvatarURL  string `json:"avatarUrl"`
	CrownTitle string `json:"crownTitle,omitempty"`
}

type MusicTrackItem struct {
	ID             string          `json:"id"`
	Title          string          `json:"title"`
	Artist         string          `json:"artist"`
	CoverURL       string          `json:"coverUrl"`
	AudioURL       string          `json:"audioUrl"`
	Category       string          `json:"category,omitempty"`
	LikesCount     int             `json:"likesCount"`
	CommentsCount  int             `json:"commentsCount"`
	ViewsCount     int             `json:"viewsCount"`
	DownloadsCount int             `json:"downloadsCount"`
	Lyrics         string          `json:"lyrics,omitempty"`
	SourceTable    string          `json:"sourceTable"`
	Caption        string          `json:"caption,omitempty"`
	CreatedAt      string          `json:"createdAt"`
	Owner          MusicTrackOwner `json:"owner"`
	Score          float64         `json:"-"`
}
