package types

type MusicEventRequest struct {
	TrackID string `json:"track_id"`
	Event   string `json:"event"` // play | like | download
}
