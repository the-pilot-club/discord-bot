package charters

import (
	"slices"

	"github.com/bwmarrin/discordgo"

	"tpc-discord-bot/internal/config"
	"tpc-discord-bot/internal/interaction"
)

// RequirePilot is checked both when opening and when submitting a form.
func RequirePilot(s *discordgo.Session, i *discordgo.InteractionCreate) bool {
	id := config.GetRoleId(i.GuildID, "Charters Pilots")
	if id != "" && i.Member != nil && i.Member.User != nil && slices.Contains(i.Member.Roles, id) {
		return true
	}
	interaction.Reject(s, i, "You need the Charters Pilot role to submit this request.")
	return false
}
