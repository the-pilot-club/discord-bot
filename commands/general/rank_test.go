package general

import "testing"

func TestRankUsesTotalXpForLegacyRecords(t *testing.T) {
	stats, err := parseLeaderboardStats(map[string]interface{}{
		"level": 1, "xp": 399, "totalXp": 499, "messageCount": 12, "rank": 4,
	})
	if err != nil {
		t.Fatal(err)
	}
	if stats.Level != 3 || stats.CurrentXp != 24 || stats.TotalXp != 499 || stats.Rank != 4 {
		t.Fatalf("unexpected recalculated stats: %+v", stats)
	}
}
