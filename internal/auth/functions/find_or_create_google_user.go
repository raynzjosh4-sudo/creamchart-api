package functions

import (
	"creamchart-api/internal/auth/types"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
	"time"
)

func (s *Store) FindOrCreateGoogleUser(info types.GoogleTokenInfo) (types.User, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	email := strings.ToLower(strings.TrimSpace(info.Email))

	if id, exists := s.idByGoogleSub[info.Sub]; exists {
		if user, ok := s.usersByID[id]; ok {
			return user, false, nil
		}
	}

	if id, exists := s.idByEmail[email]; exists {
		if user, ok := s.usersByID[id]; ok {
			user.GoogleSub = info.Sub
			if user.AvatarURL == "" && info.Picture != "" {
				user.AvatarURL = info.Picture
			}
			s.usersByID[id] = user
			s.idByGoogleSub[info.Sub] = id
			s.saveToDiskLocked()
			return user, false, nil
		}
	}

	idBytes := make([]byte, 12)
	if _, err := rand.Read(idBytes); err != nil {
		return types.User{}, false, err
	}
	id := "usr_" + hex.EncodeToString(idBytes)

	baseUsername := strings.Split(email, "@")[0]
	if baseUsername == "" {
		baseUsername = "user"
	}
	username := baseUsername
	suffix := 1
	for {
		if _, exists := s.idByUser[strings.ToLower(username)]; !exists {
			break
		}
		username = fmt.Sprintf("%s%d", baseUsername, suffix)
		suffix++
	}

	displayName := strings.TrimSpace(info.Name)
	if displayName == "" {
		displayName = username
	}

	user := types.User{
		ID:          id,
		Email:       email,
		Username:    username,
		DisplayName: displayName,
		AvatarURL:   info.Picture,
		GoogleSub:   info.Sub,
		CreatedAt:   time.Now().UTC().Format(time.RFC3339),
	}

	s.usersByID[id] = user
	s.idByEmail[email] = id
	s.idByUser[strings.ToLower(username)] = id
	s.idByGoogleSub[info.Sub] = id
	s.saveToDiskLocked()
	return user, true, nil
}
