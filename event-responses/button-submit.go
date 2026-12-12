package event_responses

import (
	"fmt"
	"slices"

	"github.com/bwmarrin/discordgo"
	"github.com/getsentry/sentry-go"

	"tpc-discord-bot/commands/general"
	"tpc-discord-bot/internal/config"
	"tpc-discord-bot/internal/interaction"
)

func HandleButtonSubmit(s *discordgo.Session, i *discordgo.InteractionCreate) {
	buttonData := i.MessageComponentData()

	if general.IsLeaderboardPaginationButton(buttonData.CustomID) {
		general.HandleLeaderboardPagination(s, i)
		return
	}

	switch buttonData.CustomID {
	case "onboarded":
		onboardedRole(s, i)
	case "giveaway":
		selfAssignedRoles(s, i, "Giveaway")
	case "ga-pilots":
		selfAssignedRoles(s, i, "GA Flights")
	case "group-flights":
		selfAssignedRoles(s, i, "Group Flights")
	case "streamers":
		selfAssignedRoles(s, i, "Streamers")
	case "insiders":
		selfAssignedRoles(s, i, "Insiders")
	case "flight-school":
		selfAssignedRoles(s, i, "Flight School")
	case "heli":
		selfAssignedRoles(s, i, "Helicopter")
	case "workshops":
		selfAssignedRoles(s, i, "Workshops")
	case "msfs":
		selfAssignedRoles(s, i, "FS2020/24")
	case "xplane":
		selfAssignedRoles(s, i, "X-Plane")
	case "p3d":
		selfAssignedRoles(s, i, "P3D")
	case "fsx":
		selfAssignedRoles(s, i, "FSX")
	}
}

func onboardedRole(s *discordgo.Session, i *discordgo.InteractionCreate) {
	roleId := config.GetRoleId(i.GuildID, "Onboarded")
	if roleId == "" {
		interaction.Reject(s, i, "That role is not configured on this server.")
		return
	}
	if slices.Contains(i.Member.Roles, roleId) {
		err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "You have already completed your onboarding steps!",
				Flags:   discordgo.MessageFlagsEphemeral,
			},
		})
		if err != nil {
			sentry.CaptureException(err)
			return
		}
		return
	}

	err := s.GuildMemberRoleAdd(i.GuildID, i.Member.User.ID, roleId)
	if err != nil {
		interaction.Fail(s, i, err, "Could not update your roles.")
		return
	}

	err = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: "Thanks for completing the onboarding! You have been granted the role!",
			Flags:   discordgo.MessageFlagsEphemeral,
		},
	})
	if err != nil {
		sentry.CaptureException(err)
		return
	}
}

func selfAssignedRoles(s *discordgo.Session, i *discordgo.InteractionCreate, roleName string) {
	roleId := config.GetRoleId(i.GuildID, roleName)
	if roleId == "" {
		interaction.Reject(s, i, "That role is not configured on this server.")
		return
	}
	isAssigned := !slices.Contains(i.Member.Roles, roleId)
	var err error
	if isAssigned {
		err = s.GuildMemberRoleAdd(i.GuildID, i.Member.User.ID, roleId)
	} else {
		err = s.GuildMemberRoleRemove(i.GuildID, i.Member.User.ID, roleId)
	}
	if err != nil {
		interaction.Fail(s, i, err, "Could not update your roles.")
		return
	}

	var content string

	if isAssigned {
		content = fmt.Sprintf("You have been assigned the %v role!", roleName)
	} else {
		content = fmt.Sprintf("The %v role has been removed!", roleName)
	}

	err = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: content,
			Flags:   discordgo.MessageFlagsEphemeral,
		},
	})
	if err != nil {
		sentry.CaptureException(err)
		return
	}
}
