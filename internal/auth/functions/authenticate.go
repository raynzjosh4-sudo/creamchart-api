package functions

import (
	"creamchart-api/internal/auth/types"
	"crypto/subtle"
)

func (s *Store) Authenticate(identifier, password string) (types.User, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	id, ok := s.idByEmail[identifier]
	if !ok {
		id, ok = s.idByUser[identifier]
	}
	if !ok {
		return types.User{}, false
	}
	user, exists := s.usersByID[id]
	if !exists {
		return types.User{}, false
	}
	candidate := HashPassword(password, user.PasswordSalt)
	if subtle.ConstantTimeCompare([]byte(candidate), []byte(user.PasswordHash)) != 1 {
		return types.User{}, false
	}
	return user, true
}
