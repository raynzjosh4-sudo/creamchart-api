package functions

import (
	"creamchart-api/internal/auth/types"
	"strings"
)

func (s *Store) FindUserByIdentifier(identifier string) (types.User, bool) {
	key := strings.ToLower(strings.TrimSpace(identifier))
	s.mu.RLock()
	defer s.mu.RUnlock()

	id, ok := s.idByEmail[key]
	if !ok {
		id, ok = s.idByUser[key]
	}
	if !ok {
		return types.User{}, false
	}
	user, exists := s.usersByID[id]
	return user, exists
}
