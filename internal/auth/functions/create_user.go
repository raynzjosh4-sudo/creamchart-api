package functions

import (
	"creamchart-api/internal/auth/types"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"strings"
	"time"
)

func (s *Store) CreateUser(email, username, password, countryCode, countryName, musicCategory string) (types.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.idByEmail[email]; exists {
		return types.User{}, errors.New("email is already registered")
	}
	unameKey := strings.ToLower(username)
	if _, exists := s.idByUser[unameKey]; exists {
		return types.User{}, errors.New("username is already taken")
	}

	saltBytes := make([]byte, 16)
	if _, err := rand.Read(saltBytes); err != nil {
		return types.User{}, err
	}
	salt := hex.EncodeToString(saltBytes)
	hash := HashPassword(password, salt)

	idBytes := make([]byte, 12)
	if _, err := rand.Read(idBytes); err != nil {
		return types.User{}, err
	}
	id := "usr_" + hex.EncodeToString(idBytes)

	user := types.User{
		ID:            id,
		Email:         email,
		Username:      username,
		DisplayName:   username,
		CountryCode:   countryCode,
		CountryName:   countryName,
		MusicCategory: musicCategory,
		CreatedAt:     time.Now().UTC().Format(time.RFC3339),
		PasswordHash:  hash,
		PasswordSalt:  salt,
	}

	s.usersByID[id] = user
	s.idByEmail[email] = id
	s.idByUser[unameKey] = id
	s.saveToDiskLocked()
	return user, nil
}
