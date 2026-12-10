package general

import (
	"errors"
	"fmt"

	"github.com/bwmarrin/discordgo"
	"github.com/getsentry/sentry-go"

	controllers "tpc-discord-bot/controllers/levels"
	"tpc-discord-bot/internal/leveling"
)

// HandleGiveXpCommand handles /givexp <user> <amount>.
func HandleGiveXpCommand(s *discordgo.Session, i *discordgo.InteractionCreate) {
	adjustXp(s, i, 1)
}

// HandleRemoveXpCommand handles /removexp <user> <amount>.
func HandleRemoveXpCommand(s *discordgo.Session, i *discordgo.InteractionCreate) {
	adjustXp(s, i, -1)
}

func adjustXp(s *discordgo.Session, i *discordgo.InteractionCreate, sign int) {
	var targetUser *discordgo.User
	var amount int
	for _, opt := range i.ApplicationCommandData().Options {
		switch opt.Name {
		case "user":
			targetUser = opt.UserValue(s)
		case "amount":
			amount = int(opt.IntValue())
		}
	}

	if targetUser == nil || amount <= 0 {
		respondEphemeral(s, i, "Please provide a user and a positive whole number of XP.")
		return
	}
	if targetUser.Bot {
		respondEphemeral(s, i, "Bots don't earn XP!")
		return
	}

	// Acknowledge right away: the API calls below can take longer than
	// Discord's 3 second interaction deadline.
	err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseDeferredChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{Flags: discordgo.MessageFlagsEphemeral},
	})
	if err != nil {
		sentry.CaptureException(err)
		return
	}

	controller := &controllers.LeaderboardController{}
	user, err := controller.FindUser(targetUser.ID, i.GuildID)
	if errors.Is(err, controllers.ErrUserNotFound) {
		editResponse(s, i, fmt.Sprintf("<@%s> isn't on the leaderboard yet.", targetUser.ID))
		return
	}
	if err != nil {
		editResponse(s, i, "Couldn't reach the leaderboard API, please try again later.")
		return
	}
	if user.NoXp {
		editResponse(s, i, "This user has XP disabled!")
		return
	}

	// Admin adjustments don't touch messageCount or the message cooldown.
	change := leveling.ApplyXpDelta(user, sign*amount)
	if err := controller.UpdateUserXp(targetUser.ID, change.Update, i.GuildID); err != nil {
		sentry.CaptureException(err)
		editResponse(s, i, "Failed to update XP, please try again later.")
		return
	}

	leveling.SyncRoleRewards(s, i.GuildID, targetUser.ID, controller, change.OldLevel, change.NewLevel)

	if change.NewLevel > change.OldLevel {
		content := fmt.Sprintf("Congrats <@%v>, you just advanced to TPC **level %v**!", targetUser.ID, change.NewLevel)
		if _, err := s.ChannelMessageSend(i.ChannelID, content); err != nil {
			sentry.CaptureException(err)
		}
	}

	verb, prep := "gave", "to"
	if sign < 0 {
		verb, prep = "removed", "from"
	}
	applied := change.NewTotalXp - change.OldTotalXp
	if applied < 0 {
		applied = -applied
	}
	msg := fmt.Sprintf("Successfully %s %d XP %s <@%s>. They now have %d total XP (level %d, %d/%d to next level).",
		verb, applied, prep, targetUser.ID, change.NewTotalXp, change.NewLevel, change.Progress.Xp, change.Progress.LevelXp)
	if change.NewLevel != change.OldLevel {
		msg += fmt.Sprintf("\nLevel changed: %d → %d.", change.OldLevel, change.NewLevel)
	}
	editResponse(s, i, msg)
}

func respondEphemeral(s *discordgo.Session, i *discordgo.InteractionCreate, content string) {
	err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: content,
			Flags:   discordgo.MessageFlagsEphemeral,
		},
	})
	if err != nil {
		sentry.CaptureException(err)
	}
}

func editResponse(s *discordgo.Session, i *discordgo.InteractionCreate, content string) {
	if _, err := s.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{Content: &content}); err != nil {
		sentry.CaptureException(err)
	}
}
