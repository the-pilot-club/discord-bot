package fcp

import (
	"fmt"
	"time"

	"github.com/bwmarrin/discordgo"
	"github.com/getsentry/sentry-go"
	"github.com/the-pilot-club/tpcgo"

	"tpc-discord-bot/internal/config"
	"tpc-discord-bot/internal/interaction"
)

func FCPSession() (session *tpcgo.Session, err error) {

	s, errr := tpcgo.NewSession(tpcgo.SessionConfig{
		FCPKey:     config.FCPToken,
		FCPEnv:     config.FCPEnv,
		CoreApiKey: config.CoreAPIToken,
	})
	if errr != nil {
		sentry.CaptureException(errr)
		return nil, errr
	}
	return s, nil

}

func GetFcpCallsign(s *discordgo.Session, i *discordgo.InteractionCreate) {

	if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{Type: discordgo.InteractionResponseDeferredChannelMessageWithSource}); err != nil {
		sentry.CaptureException(err)
		return
	}
	options := i.ApplicationCommandData().Options
	fcp, err := FCPSession()
	if err != nil {
		interaction.EditFailure(s, i, err, "Could not retrieve this member’s callsign.")
		return
	}
	member := options[0].UserValue(nil)
	call, err := fcp.GetFCPCallsign(member.ID)
	if err != nil || call == nil {
		interaction.EditFailure(s, i, err, "Could not retrieve this member’s callsign.")
		return
	}

	m, err := s.GuildMember(i.GuildID, member.ID)
	if err != nil {
		interaction.EditFailure(s, i, err, "Could not retrieve this member’s callsign.")
		return
	}

	label := "Not Set"
	if call.Callsign != 0 {
		label = fmt.Sprintf("TPC%d", call.Callsign)
	}
	embed := &discordgo.MessageEmbed{
		Author: &discordgo.MessageEmbedAuthor{
			Name:    m.Nick,
			IconURL: m.User.AvatarURL(""),
		},
		Description: "TPC Callsign: " + label,
		Color:       3651327,
		Footer: &discordgo.MessageEmbedFooter{
			Text:    "Made by TPC Tech Team",
			IconURL: "https://static1.squarespace.com/static/614689d3918044012d2ac1b4/t/616ff36761fabc72642806e3/1634726781251/TPC_FullColor_TransparentBg_1280x1024_72dpi.png",
		},
		Timestamp: time.Now().Format(time.RFC3339),
	}

	_, err = s.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{Embeds: &[]*discordgo.MessageEmbed{embed}})
	if err != nil {
		sentry.CaptureException(err)
	}
}
