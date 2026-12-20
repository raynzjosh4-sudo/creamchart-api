package functions

import (
	"creamchart-api/internal/auth/types"
	"encoding/json"
	"os"
	"path/filepath"
)

func (s *Store) saveToDiskLocked() {
	if s.storePath == "" {
		return
	}
	_ = os.MkdirAll(filepath.Dir(s.storePath), 0o755)
	list := make([]types.User, 0, len(s.usersByID))
	for _, u := range s.usersByID {
		list = append(list, u)
	}
	raw, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return
	}
	_ = os.WriteFile(s.storePath, raw, 0o600)
}
