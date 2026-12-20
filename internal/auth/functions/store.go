package functions

import (
	"creamchart-api/internal/auth/types"
	"sync"
)

type Store struct {
	mu            sync.RWMutex
	usersByID     map[string]types.User
	idByEmail     map[string]string
	idByUser      map[string]string
	idByGoogleSub map[string]string
	secret        []byte
	storePath     string
}

func NewStore(secret string, storePath string) *Store {
	if secret == "" {
		secret = "creamchart-dev-secret-change-me"
	}
	s := &Store{
		usersByID:     make(map[string]types.User),
		idByEmail:     make(map[string]string),
		idByUser:      make(map[string]string),
		idByGoogleSub: make(map[string]string),
		secret:        []byte(secret),
		storePath:     storePath,
	}
	s.loadFromDisk()
	return s
}

func (s *Store) IsUsernameAvailable(username string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	_, exists := s.idByUser[username]
	return !exists
}

func (s *Store) GetUserByID(userID string) (types.User, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	user, exists := s.usersByID[userID]
	return user, exists
}
