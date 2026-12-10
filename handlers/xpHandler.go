package handlers

import (
	"errors"
	"fmt"
	"time"

	"github.com/bwmarrin/discordgo"
	"github.com/getsentry/sentry-go"

	controllers "tpc-discord-bot/controllers/levels"
	"tpc-discord-bot/internal/config"
	"tpc-discord-bot/internal/leveling"
)

// xpRate multiplies the XP awarded per message (1.0 = MEE6 default).
const xpRate = 1.0

func HandleXpGive(s *discordgo.Session, m *discordgo.MessageCreate) {
	// Skip if message is from bot or not in guild
	if m.Author == nil || m.Author.Bot || m.GuildID == "" || !config.GetXpGiveEnabled(m.GuildID) {
		return
	}

	// Skip if message is from Serge
	if m.Author.ID == "524567291128709140" {
		return
	}

	channel, err := s.State.Channel(m.ChannelID)
	if err != nil {
		channel, err = s.Channel(m.ChannelID)
		if err != nil {
			return
		}
	}
	if !config.ValidXpChannel(m.GuildID, channel) {
		return
	}

	controller := &controllers.LeaderboardController{}
	xpToAssign := int(float64(leveling.RandomMessageXp()) * xpRate)
	nextAllowed := time.Now().Add(leveling.MessageCooldown).UnixMilli()

	user, err := controller.FindUser(m.Author.ID, m.GuildID)
	if errors.Is(err, controllers.ErrUserNotFound) {
		// First message: create the user with this message's XP.
		change := leveling.ApplyXpDelta(&controllers.LeaderboardUser{}, xpToAssign)
		change.Update.MessageLastSent = &nextAllowed
		if err := controller.AddUser(m.Author.ID, m.GuildID, change.Update); err != nil {
			sentry.CaptureException(err)
		}
		return
	}
	if err != nil {
		// API error: don't create a duplicate user, just skip this message.
		return
	}

	if user.NoXp {
		return
	}

	// messageLastSent holds the earliest time (unix ms) the next message may earn XP.
	if int64(user.MessageLastSent) > time.Now().UnixMilli() {
		return
	}

	change := leveling.ApplyXpDelta(user, xpToAssign)
	messageCount := user.MessageCount + 1
	change.Update.MessageCount = &messageCount
	change.Update.MessageLastSent = &nextAllowed

	if err := controller.UpdateUserXp(m.Author.ID, change.Update, m.GuildID); err != nil {
		sentry.CaptureException(err)
		return
	}

	if change.NewLevel > change.OldLevel {
		content := fmt.Sprintf("Congrats <@%v>, you just advanced to TPC **level %v**!", m.Author.ID, change.NewLevel)
		if _, err := s.ChannelMessageSend(m.ChannelID, content); err != nil {
			sentry.CaptureException(err)
		}
	}

	leveling.SyncRoleRewards(s, m.GuildID, m.Author.ID, controller, change.OldLevel, change.NewLevel)
}
