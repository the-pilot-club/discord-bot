package general

import (
	"testing"

	"github.com/bwmarrin/discordgo"

	controllers "tpc-discord-bot/controllers/levels"
)

func TestPaginationBoundaries(t *testing.T) {
	for _, total := range []int{0, 1, leaderboardCommandLimit, leaderboardCommandLimit + 1, 10000} {
		for offset := 0; offset <= max(0, total-1); offset += leaderboardCommandLimit {
			rows := leaderboardPaginationComponents(&controllers.LeaderboardPage{TotalCount: total}, offset)
			if total <= leaderboardCommandLimit {
				if len(rows) != 0 {
					t.Fatal("unexpected navigation")
				}
				continue
			}
			buttons := rows[0].(discordgo.ActionsRow).Components
			seen := map[string]bool{}
			for index, c := range buttons {
				b := c.(discordgo.Button)
				if seen[b.CustomID] {
					t.Fatalf("total=%d offset=%d duplicate ID %q", total, offset, b.CustomID)
				}
				seen[b.CustomID] = true
				if b.Disabled != (index == 1 || index == 0 && offset == 0 || index == 2 && offset+leaderboardCommandLimit >= total) {
					t.Fatal("incorrect disabled state")
				}
				if !b.Disabled {
					got, err := leaderboardOffsetFromCustomID(b.CustomID)
					if err != nil || got != offset+(index-1)*leaderboardCommandLimit {
						t.Fatalf("bad navigation %v", b)
					}
				}
			}
		}
	}
}
