package functions

import (
	"creamchart-api/internal/music/types"
	"math"
	"sort"
	"strings"
	"time"
)

func RankMusicFeed(candidates []types.MusicTrackItem, signals types.UserMusicSignals, mode string, now time.Time) []types.MusicTrackItem {
	scored := make([]types.MusicTrackItem, len(candidates))
	copy(scored, candidates)

	for i := range scored {
		t := &scored[i]
		ageHours := 72.0
		if parsed, err := time.Parse(time.RFC3339, t.CreatedAt); err == nil {
			diff := now.Sub(parsed).Hours()
			if diff >= 0 {
				ageHours = diff
			}
		}

		recency := math.Exp(-ageHours / 36.0)
		engagement := math.Log10(1.0 + float64(t.LikesCount*2+t.CommentsCount*3+t.DownloadsCount*4) + float64(t.ViewsCount)*0.2)

		if strings.EqualFold(mode, "trending") {
			t.Score = engagement*2.0 + recency*0.8
			continue
		}

		score := recency + engagement
		if signals.FollowedAuthorIDs[t.Owner.ID] {
			score += 2.5
		}
		if signals.PreferredCategory != "" && strings.EqualFold(t.Category, signals.PreferredCategory) {
			score += 1.5
		}
		if signals.SeenTrackIDs[t.ID] {
			score -= 3.5
		}
		t.Score = score
	}

	sort.SliceStable(scored, func(i, j int) bool {
		return scored[i].Score > scored[j].Score
	})

	return applyArtistDiversity(scored, 2)
}

func applyArtistDiversity(items []types.MusicTrackItem, maxPerWindow int) []types.MusicTrackItem {
	if len(items) <= maxPerWindow {
		return items
	}
	result := make([]types.MusicTrackItem, 0, len(items))
	deferred := make([]types.MusicTrackItem, 0)
	counts := make(map[string]int)

	for _, item := range items {
		key := item.Owner.ID
		if key == "" {
			key = item.Artist
		}
		if counts[key] < maxPerWindow {
			result = append(result, item)
			counts[key]++
		} else {
			deferred = append(deferred, item)
		}
	}
	return append(result, deferred...)
}
