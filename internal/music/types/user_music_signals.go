package types

type UserMusicSignals struct {
	UserID            string
	PreferredCategory string
	FollowedAuthorIDs map[string]bool
	SeenTrackIDs      map[string]bool
	LikedTrackIDs     map[string]bool
}
