package leveling

import (
	"errors"
	"hash/maphash"
	"math/rand"
	"sync"
	"time"

	controllers "tpc-discord-bot/controllers/levels"
	"tpc-discord-bot/internal/config"

	"github.com/bwmarrin/discordgo"
	"github.com/getsentry/sentry-go"
)

const (
	MinMessageXp    = 15
	MaxMessageXp    = 25
	MessageCooldown = time.Minute
)

// RandomMessageXp returns the XP awarded for a single message.
func RandomMessageXp() int {
	return rand.Intn(MaxMessageXp-MinMessageXp+1) + MinMessageXp
}

var ErrXpDisabled = errors.New("XP disabled")
var ErrNoRecord = errors.New("no leaderboard record")

// XpForNextLevel uses the MEE6 cost for advancing one level.
func XpForNextLevel(currentLevel int) int {
	return 5*currentLevel*currentLevel + 50*currentLevel + 100
}

type UserProgress struct {
	Level       int
	CurrentXp   int
	TotalXp     int
	NextLevelXp int
}

type UserProgressChange struct {
	Before         UserProgress
	After          UserProgress
	RequestedDelta int
	AppliedDelta   int
}

type leaderboardXpStore interface {
	FindUserStats(id, guildID string) (*controllers.UserStats, bool, error)
	CreateUserRecord(data controllers.UserCreate, guildID string) error
	UpdateUserXpState(id string, level, xp, totalXp, levelXp int, guildID string) error
}

// A bounded set of locks serializes read-modify-write operations within
// this process. Independent bot and cron processes still need API-side atomicity.
var xpLocks [256]sync.Mutex
var xpSeed = maphash.MakeSeed()

func LockMemberXP(guildID, userID string) func() {
	lock := &xpLocks[maphash.String(xpSeed, guildID+"/"+userID)%uint64(len(xpLocks))]
	lock.Lock()
	return lock.Unlock
}

func AwardXp(s *discordgo.Session, controller *controllers.LeaderboardController, guildID, userID string, amount int) (UserProgressChange, error) {
	return awardXp(controller, guildID, userID, amount, func(newLevel int) {
		SyncRoleRewards(s, guildID, userID, controller, newLevel)
	})
}

func awardXp(store leaderboardXpStore, guildID, userID string, amount int, syncRoleRewards func(newLevel int)) (UserProgressChange, error) {
	unlock := LockMemberXP(guildID, userID)
	defer unlock()
	stats, found, err := store.FindUserStats(userID, guildID)
	if err != nil {
		return UserProgressChange{}, err
	}

	if stats == nil {
		stats = &controllers.UserStats{}
	}

	if stats.NoXp {
		return UserProgressChange{}, ErrXpDisabled
	}
	if !found && amount < 0 {
		return UserProgressChange{}, ErrNoRecord
	}
	change := ApplyXpDelta(stats.TotalXp, amount)
	if !found {
		err = store.CreateUserRecord(controllers.UserCreate{
			GuildID:         guildID,
			UserID:          userID,
			MessageCount:    0,
			Xp:              change.After.CurrentXp,
			TotalXp:         change.After.TotalXp,
			LevelXp:         change.After.NextLevelXp,
			Level:           change.After.Level,
			Rank:            0,
			NoXp:            false,
			MessageLastSent: 0,
		}, guildID)
	} else {
		err = store.UpdateUserXpState(
			userID,
			change.After.Level,
			change.After.CurrentXp,
			change.After.TotalXp,
			change.After.NextLevelXp,
			guildID,
		)
	}
	if err != nil {
		return UserProgressChange{}, err
	}

	if syncRoleRewards != nil {
		syncRoleRewards(change.After.Level)
	}
	return change, nil
}

func TotalXpForLevel(l int) int {
	total := 0
	for i := 0; i < l; i++ {
		total += XpForNextLevel(i)
	}
	return total
}

func ProgressFromTotalXp(totalXp int) UserProgress {
	if totalXp < 0 {
		totalXp = 0
	}

	level := 0
	currentXp := totalXp

	for {
		nextLevelXp := XpForNextLevel(level)
		if currentXp < nextLevelXp {
			return UserProgress{
				Level:       level,
				CurrentXp:   currentXp,
				TotalXp:     totalXp,
				NextLevelXp: nextLevelXp,
			}
		}

		currentXp -= nextLevelXp
		level++
	}
}

// Stored level and in-level XP may still reflect the previous curve.
func ApplyXpDelta(totalXp, delta int) UserProgressChange {
	before := ProgressFromTotalXp(totalXp)
	afterTotalXp := before.TotalXp + delta
	if afterTotalXp < 0 {
		afterTotalXp = 0
	}

	after := ProgressFromTotalXp(afterTotalXp)

	return UserProgressChange{
		Before:         before,
		After:          after,
		RequestedDelta: delta,
		AppliedDelta:   after.TotalXp - before.TotalXp,
	}
}

// CalculateUserLevel calculates the user's level and required XP for next level
func CalculateUserLevel(currentLevel, currentXp int) (level, requiredXp int) {
	xpForNextLevel := XpForNextLevel(currentLevel)

	if currentXp >= xpForNextLevel {
		return currentLevel + 1, xpForNextLevel
	}

	return currentLevel, xpForNextLevel
}

func SyncRoleRewards(s *discordgo.Session, guildID string, userID string,
	controller *controllers.LeaderboardController, newLevel int) {

	roleRewards := config.GetRoleRewards(guildID)
	if len(roleRewards) == 0 {
		return
	}

	member, err := s.State.Member(guildID, userID)
	if err != nil || member == nil {
		member, err = s.GuildMember(guildID, userID)
		if err != nil {
			sentry.CaptureException(err)
		}
	}

	currentRoles := make(map[string]struct{}, len(roleRewards))
	knownRoles := member != nil
	if member != nil {
		for _, roleID := range member.Roles {
			currentRoles[roleID] = struct{}{}
		}
	}

	highestRewardLevel := -1
	highestRewardRoleID := ""

	for _, reward := range roleRewards {
		if reward.Level <= newLevel {
			if _, hasRole := currentRoles[reward.RoleID]; !hasRole || !knownRoles {
				if err := s.GuildMemberRoleAdd(guildID, userID, reward.RoleID); err == nil {
					currentRoles[reward.RoleID] = struct{}{}
				} else {
					sentry.CaptureException(err)
					continue
				}
			}

			if reward.Level >= highestRewardLevel {
				highestRewardLevel = reward.Level
				highestRewardRoleID = reward.RoleID
			}

			continue
		}

		if _, hasRole := currentRoles[reward.RoleID]; hasRole || !knownRoles {
			if err := s.GuildMemberRoleRemove(guildID, userID, reward.RoleID); err == nil {
				delete(currentRoles, reward.RoleID)
			} else {
				sentry.CaptureException(err)
			}
		}
	}

	if err := controller.UpdateUserRole(userID, highestRewardRoleID, guildID); err != nil {
		sentry.CaptureException(err)
	}
}

// CheckRoleRewards checks and assigns role rewards based on level.
func CheckRoleRewards(s *discordgo.Session, guildID string, userID string,
	controller *controllers.LeaderboardController, newLevel int) {

	SyncRoleRewards(s, guildID, userID, controller, newLevel)
}
