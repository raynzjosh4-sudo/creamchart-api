package functions

import (
	"creamchart-api/internal/auth/types"
	"encoding/json"
	"os"
	"strings"
)

func (s *Store) loadFromDisk() {
	if s.storePath == "" {
		return
	}
	raw, err := os.ReadFile(s.storePath)
	if err != nil {
		return
	}
	var list []types.User
	if err := json.Unmarshal(raw, &list); err != nil {
		return
	}
	for _, u := range list {
		s.usersByID[u.ID] = u
		s.idByEmail[strings.ToLower(u.Email)] = u.ID
		s.idByUser[strings.ToLower(u.Username)] = u.ID
		if u.GoogleSub != "" {
			s.idByGoogleSub[u.GoogleSub] = u.ID
		}
	}
}
