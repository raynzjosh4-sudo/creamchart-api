package functions

import (
	"creamchart-api/internal/music/types"
	"sync"
)

type MusicEventStore struct {
	mu    sync.RWMutex
	liked map[string]map[string]bool
	seen  map[string]map[string]bool
}

func NewMusicEventStore() *MusicEventStore {
	return &MusicEventStore{
		liked: make(map[string]map[string]bool),
		seen:  make(map[string]map[string]bool),
	}
}

func (s *MusicEventStore) Record(userID, trackID, event string) {
	if userID == "" || trackID == "" {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if event == "like" {
		if s.liked[userID] == nil {
			s.liked[userID] = make(map[string]bool)
		}
		s.liked[userID][trackID] = true
		return
	}
	if s.seen[userID] == nil {
		s.seen[userID] = make(map[string]bool)
	}
	s.seen[userID][trackID] = true
}

func (s *MusicEventStore) GetSignals(userID, preferredCategory string) types.UserMusicSignals {
	s.mu.RLock()
	defer s.mu.RUnlock()
	seenCopy := make(map[string]bool)
	for k, v := range s.seen[userID] {
		seenCopy[k] = v
	}
	likedCopy := make(map[string]bool)
	for k, v := range s.liked[userID] {
		likedCopy[k] = v
	}
	return types.UserMusicSignals{
		UserID:            userID,
		PreferredCategory: preferredCategory,
		FollowedAuthorIDs: make(map[string]bool),
		SeenTrackIDs:      seenCopy,
		LikedTrackIDs:     likedCopy,
	}
}
