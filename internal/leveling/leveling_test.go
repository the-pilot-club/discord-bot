package leveling

import (
	"testing"

	controllers "tpc-discord-bot/controllers/levels"
)

func TestXpForLevel(t *testing.T) {
	// MEE6: 5*L^2 + 50*L + 100
	cases := map[int]int{0: 100, 1: 155, 2: 220, 3: 295, 10: 1100}
	for lvl, want := range cases {
		if got := XpForLevel(lvl); got != want {
			t.Errorf("XpForLevel(%d) = %d, want %d", lvl, got, want)
		}
	}
}

func TestTotalXpForLevel(t *testing.T) {
	cases := map[int]int{0: 0, 1: 100, 2: 255, 5: 1150, 10: 4675, 15: 11825, 25: 42000, 35: 101675}
	for lvl, want := range cases {
		if got := TotalXpForLevel(lvl); got != want {
			t.Errorf("TotalXpForLevel(%d) = %d, want %d", lvl, got, want)
		}
	}
}

func TestProgressFromTotalXp(t *testing.T) {
	cases := []struct {
		total int
		want  Progress
	}{
		{-50, Progress{0, 0, 100}},
		{0, Progress{0, 0, 100}},
		{99, Progress{0, 99, 100}},
		{100, Progress{1, 0, 155}},
		{254, Progress{1, 154, 155}},
		{255, Progress{2, 0, 220}},
		{42000, Progress{25, 0, XpForLevel(25)}},
		{41999, Progress{24, XpForLevel(24) - 1, XpForLevel(24)}},
	}
	for _, c := range cases {
		if got := ProgressFromTotalXp(c.total); got != c.want {
			t.Errorf("ProgressFromTotalXp(%d) = %+v, want %+v", c.total, got, c.want)
		}
	}
}

func TestRoundTrip(t *testing.T) {
	for lvl := 0; lvl <= 200; lvl++ {
		if got := ProgressFromTotalXp(TotalXpForLevel(lvl)).Level; got != lvl {
			t.Fatalf("level %d round-trips to %d", lvl, got)
		}
	}
}

func TestRandomMessageXpRange(t *testing.T) {
	seen := map[int]bool{}
	for i := 0; i < 10000; i++ {
		xp := RandomMessageXp()
		if xp < MinMessageXp || xp > MaxMessageXp {
			t.Fatalf("RandomMessageXp() = %d, outside %d-%d", xp, MinMessageXp, MaxMessageXp)
		}
		seen[xp] = true
	}
	if len(seen) != MaxMessageXp-MinMessageXp+1 {
		t.Errorf("expected all %d values, saw %d", MaxMessageXp-MinMessageXp+1, len(seen))
	}
}

func TestApplyXpDelta(t *testing.T) {
	t.Run("gain multiple levels at once", func(t *testing.T) {
		c := ApplyXpDelta(&controllers.LeaderboardUser{TotalXp: 0, Level: 0}, 4675)
		if c.NewLevel != 10 || c.OldLevel != 0 || c.NewTotalXp != 4675 {
			t.Fatalf("got %+v", c)
		}
		if c.Update.Level != 10 || c.Update.Xp != 0 || c.Update.LevelXp != XpForLevel(10) || c.Update.TotalXp != 4675 {
			t.Fatalf("bad update %+v", c.Update)
		}
	})
	t.Run("overflow carries into next level", func(t *testing.T) {
		c := ApplyXpDelta(&controllers.LeaderboardUser{TotalXp: 90, Level: 0}, 20)
		if c.NewLevel != 1 || c.Progress.Xp != 10 {
			t.Fatalf("got %+v", c)
		}
	})
	t.Run("removal drops level", func(t *testing.T) {
		c := ApplyXpDelta(&controllers.LeaderboardUser{TotalXp: 300, Level: 2}, -100)
		if c.NewLevel != 1 || c.NewTotalXp != 200 || c.Progress.Xp != 100 {
			t.Fatalf("got %+v", c)
		}
	})
	t.Run("removal clamps at zero", func(t *testing.T) {
		c := ApplyXpDelta(&controllers.LeaderboardUser{TotalXp: 50, Level: 0}, -500)
		if c.NewLevel != 0 || c.NewTotalXp != 0 || c.Update.TotalXp != 0 {
			t.Fatalf("got %+v", c)
		}
	})
	t.Run("admin update leaves cooldown and message count alone", func(t *testing.T) {
		c := ApplyXpDelta(&controllers.LeaderboardUser{TotalXp: 10}, 5)
		if c.Update.MessageCount != nil || c.Update.MessageLastSent != nil {
			t.Fatalf("expected nil messageCount/messageLastSent, got %+v", c.Update)
		}
	})
}
