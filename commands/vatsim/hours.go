package vatsim

import (
	"fmt"

	"github.com/bwmarrin/discordgo"
	"github.com/getsentry/sentry-go"
)

type Hours struct {
	Id    int     `json:"id"`
	ATC   float64 `json:"atc"`
	Pilot float64 `json:"pilot"`
	S1    float64 `json:"s1"`
	S2    float64 `json:"s2"`
	S3    float64 `json:"s3"`
	C1    float64 `json:"c1"`
	C3    float64 `json:"c3"`
	I1    float64 `json:"i1"`
	I3    float64 `json:"i3"`
	SUP   float64 `json:"sup"`
	ADM   float64 `json:"adm"`
}

func HoursCommand(s *discordgo.Session, i *discordgo.InteractionCreate) {
	var hours Hours
	if !vatsimLookup(s, i, true, &hours) {
		return
	}
	user := i.User
	name := ""
	if i.Member != nil {
		user = i.Member.User
		name = i.Member.Nick
	}
	if name == "" {
		name = user.Username
	}
	pilotHours := discordgo.MessageEmbedField{
		Name:  "Pilot Hours",
		Value: fmt.Sprintf("%v", hours.Pilot),
	}

	atcHours := discordgo.MessageEmbedField{
		Name:  "ATC Hours",
		Value: fmt.Sprintf("%v", hours.ATC),
	}

	supHours := discordgo.MessageEmbedField{
		Name:  "Supervisor / Administrator Hours",
		Value: fmt.Sprintf("%v", hours.SUP+hours.ADM),
	}

	embed := discordgo.MessageEmbed{
		Author: &discordgo.MessageEmbedAuthor{
			Name:    name,
			IconURL: user.AvatarURL(""),
		},
		Title: "Your hours on VATSIM!",
		Color: 3651327,
		Fields: []*discordgo.MessageEmbedField{
			&pilotHours,
			&atcHours,
			&supHours,
		},
		Footer: &discordgo.MessageEmbedFooter{
			Text:    "Made by TPC Dev Team",
			IconURL: "https://static1.squarespace.com/static/614689d3918044012d2ac1b4/t/616ff36761fabc72642806e3/1634726781251/TPC_FullColor_TransparentBg_1280x1024_72dpi.png",
		},
	}

	_, err := s.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{Embeds: &[]*discordgo.MessageEmbed{&embed}})
	if err != nil {
		sentry.CaptureException(err)
	}
}
