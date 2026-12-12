package handlers

import (
	"fmt"
	"time"

	"github.com/getsentry/sentry-go"

	controllers "tpc-discord-bot/controllers/levels"
	"tpc-discord-bot/internal/config"
	"tpc-discord-bot/internal/leveling"

	"github.com/bwmarrin/discordgo"
)

func HandleXpGive(s *discordgo.Session, m *discordgo.MessageCreate) {
	// Skip if message is from bot or not in guild
	if m.Author == nil || m.Author.Bot || m.GuildID == "" || !config.GetXpGiveEnabled(m.GuildID) {
		return
	}

	// Skip if message is from Serge
	if m.Author.ID == "524567291128709140" {
		return
	}

	controller := &controllers.LeaderboardController{}

	// Get channel
	channel, err := xpChannel(s, m.ChannelID)
	if err != nil {
		return
	}

	// Skip if the channel (or a category/channel it lives under) has XP disabled
	if !config.ValidXpChannel(m.GuildID, channel, xpChannelAncestors(s, channel)...) {
		return
	}

	unlock := leveling.LockMemberXP(m.GuildID, m.Author.ID)
	defer unlock()
	// Find or create user
	user, found, err := controller.FindUserStats(m.Author.ID, m.GuildID)
	if err != nil {
		sentry.CaptureException(err)
		return
	}
	now := time.Now()
	if !found {
		initialProgress := leveling.ProgressFromTotalXp(leveling.RandomMessageXp())
		err = controller.CreateUserRecord(controllers.UserCreate{
			GuildID:         m.GuildID,
			UserID:          m.Author.ID,
			MessageCount:    1,
			Xp:              initialProgress.CurrentXp,
			TotalXp:         initialProgress.TotalXp,
			LevelXp:         initialProgress.NextLevelXp,
			Level:           initialProgress.Level,
			Rank:            0,
			NoXp:            false,
			MessageLastSent: now.Add(leveling.MessageCooldown).UnixMilli(),
		}, m.GuildID)
		if err != nil {
			sentry.CaptureException(err)
		}
		return
	}

	if user.NoXp || user.MessageLastSent > now.UnixMilli() {
		return
	}
	change := leveling.ApplyXpDelta(user.TotalXp, leveling.RandomMessageXp())
	err = controller.UpdateUserPoints(
		m.Author.ID,
		change.After.Level,
		user.MessageCount+1,
		change.After.CurrentXp,
		change.After.TotalXp,
		change.After.NextLevelXp,
		now.Add(leveling.MessageCooldown).UnixMilli(),
		m.GuildID,
	)
	if err != nil {
		sentry.CaptureException(err)
		return
	}

	if change.After.Level > user.Level {
		content := fmt.Sprintf("Congrats <@%v>, you just advanced to TPC **level %v**!", m.Author.ID, change.After.Level)
		_, err = s.ChannelMessageSend(m.ChannelID, content)
		if err != nil {
			sentry.CaptureException(err)
		}
	}
	if change.After.Level != user.Level {
		leveling.SyncRoleRewards(s, m.GuildID, m.Author.ID, controller, change.After.Level)
	}
}

// helper func to walk up from a channel to collect its parent channel and
// category, so ValidXpChannel can honour XP being disabled on a thread's parent
// channel or its category.
func xpChannelAncestors(s *discordgo.Session, channel *discordgo.Channel) []*discordgo.Channel {
	var ancestors []*discordgo.Channel
	current := channel
	for i := 0; i < 2 && current != nil && current.ParentID != ""; i++ {
		parent, err := xpChannel(s, current.ParentID)
		if err != nil || parent == nil {
			break
		}
		ancestors = append(ancestors, parent)
		current = parent
	}
	return ancestors
}

func xpChannel(s *discordgo.Session, id string) (*discordgo.Channel, error) {
	if channel, err := s.State.Channel(id); err == nil && channel != nil {
		return channel, nil
	}
	return s.Channel(id)
}
