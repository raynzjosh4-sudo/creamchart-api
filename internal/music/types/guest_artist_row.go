package types

import "encoding/json"

type GuestArtistRow struct {
	AuthorID     string            `json:"author_id"`
	AuthorName   string            `json:"author_name"`
	AuthorAvatar *string           `json:"author_avatar"`
	Posts        []json.RawMessage `json:"posts"`
}
