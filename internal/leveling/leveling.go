// Package leveling implements a MEE6-style XP/level system.
//
//   - Each message (at most once per MessageCooldown) earns a random
//     MinMessageXp..MaxMessageXp XP.
//   - Going from level L to L+1 costs 5*L^2 + 50*L + 100 XP.
//   - TotalXp is the only real state; level and progress are derived from it,
//     so adding and removing XP are the same operation with a different sign.
package leveling

import (
	"math/rand"
	"time"

	"github.com/bwmarrin/discordgo"
	"github.com/getsentry/sentry-go"

	controllers "tpc-discord-bot/controllers/levels"
	"tpc-discord-bot/internal/config"
)

const (
	MinMessageXp    = 15
	MaxMessageXp    = 25
	MessageCooldown = time.Minute
)

// Progress describes where a total XP amount puts a user.
type Progress struct {
	Level   int // current level
	Xp      int // XP earned inside the current level
	LevelXp int // XP needed to go from Level to Level+1
}

// XpForLevel returns the XP needed to go from level l to level l+1.
func XpForLevel(l int) int {
	return 5*l*l + 50*l + 100
}

// TotalXpForLevel returns the total XP needed to reach level l from zero.
func TotalXpForLevel(l int) int {
	total := 0
	for i := 0; i < l; i++ {
		total += XpForLevel(i)
	}
	return total
}

// ProgressFromTotalXp derives level and in-level progress from total XP.
// Negative totals are treated as zero.
func ProgressFromTotalXp(total int) Progress {
	if total < 0 {
		total = 0
	}
	level := 0
	for total >= XpForLevel(level) {
		total -= XpForLevel(level)
		level++
	}
	return Progress{Level: level, Xp: total, LevelXp: XpForLevel(level)}
}

// RandomMessageXp returns the XP awarded for a single message.
func RandomMessageXp() int {
	return rand.Intn(MaxMessageXp-MinMessageXp+1) + MinMessageXp
}

// Change is the outcome of applying an XP delta to a user.
type Change struct {
	OldLevel   int
	NewLevel   int
	OldTotalXp int
	NewTotalXp int
	Progress   Progress
	Update     controllers.XpUpdate
}

// ApplyXpDelta computes the new state after adding delta (negative to remove)
// to the user's total XP. Total XP never goes below zero. It does not write
// anything; pass Change.Update to the controller.
func ApplyXpDelta(user *controllers.LeaderboardUser, delta int) Change {
	newTotal := max(0, user.TotalXp+delta)
	p := ProgressFromTotalXp(newTotal)
	return Change{
		OldLevel:   user.Level,
		NewLevel:   p.Level,
		OldTotalXp: user.TotalXp,
		NewTotalXp: newTotal,
		Progress:   p,
		Update: controllers.XpUpdate{
			Level:   p.Level,
			Xp:      p.Xp,
			TotalXp: newTotal,
			LevelXp: p.LevelXp,
		},
	}
}

// SyncRoleRewards adds every reward role unlocked between oldLevel and
// newLevel, and removes every reward role lost when the level goes down.
// It also records the highest reward role the user now holds.
func SyncRoleRewards(s *discordgo.Session, guildID, userID string,
	controller *controllers.LeaderboardController, oldLevel, newLevel int) {

	if oldLevel == newLevel {
		return
	}

	roleRewards := config.GetRoleRewards(guildID)
	changed := false
	highestRole, highestLevel := "", -1

	for _, reward := range roleRewards {
		switch {
		case reward.Level > oldLevel && reward.Level <= newLevel:
			if err := s.GuildMemberRoleAdd(guildID, userID, reward.RoleID); err != nil {
				sentry.CaptureException(err)
			} else {
				changed = true
			}
		case reward.Level > newLevel && reward.Level <= oldLevel:
			if err := s.GuildMemberRoleRemove(guildID, userID, reward.RoleID); err != nil {
				sentry.CaptureException(err)
			} else {
				changed = true
			}
		}
		if reward.Level <= newLevel && reward.Level > highestLevel {
			highestRole, highestLevel = reward.RoleID, reward.Level
		}
	}

	if changed {
		if err := controller.UpdateUserRole(userID, highestRole, guildID); err != nil {
			sentry.CaptureException(err)
		}
	}
}
