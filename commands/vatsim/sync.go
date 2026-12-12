package vatsim

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"
	"github.com/carlmjohnson/requests"
	"github.com/getsentry/sentry-go"

	"tpc-discord-bot/internal/config"
	"tpc-discord-bot/internal/interaction"
)

type CidResponse struct {
	Id     string `json:"id"`
	UserId string `json:"user_id"`
}

type V2Response struct {
	Rating      int `json:"rating"`
	PilotRating int `json:"pilotrating"`
}

func lookupCID(ctx context.Context, userID string) (string, error) {
	var cid CidResponse
	err := requests.URL("https://api.vatsim.net").Pathf("/v2/members/discord/%s", userID).CheckStatus(200).ToJSON(&cid).Fetch(ctx)
	if err == nil && cid.UserId == "" {
		err = fmt.Errorf("missing VATSIM ID")
	}
	return cid.UserId, err
}

func vatsimLookup(s *discordgo.Session, i *discordgo.InteractionCreate, stats bool, target any) bool {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	user := i.User
	if i.Member != nil {
		user = i.Member.User
	}
	if user == nil {
		return false
	}
	if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{Type: discordgo.InteractionResponseDeferredChannelMessageWithSource, Data: &discordgo.InteractionResponseData{Flags: discordgo.MessageFlagsEphemeral}}); err != nil {
		sentry.CaptureException(err)
		return false
	}
	id, err := lookupCID(ctx, user.ID)
	if requests.HasStatusErr(err, 404) {
		msg := "Please connect your VATSIM account to the VATSIM Community Hub!"
		buttons := []discordgo.MessageComponent{discordgo.ActionsRow{Components: []discordgo.MessageComponent{discordgo.Button{URL: "https://community.vatsim.net", Label: "Connect my Account!", Style: discordgo.LinkButton}}}}
		_, err = s.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{Content: &msg, Components: &buttons})
		if err != nil {
			sentry.CaptureException(err)
		}
		return false
	}
	if err == nil {
		path := "/v2/members/%s"
		if stats {
			path += "/stats"
		}
		err = requests.URL("https://api.vatsim.net").Pathf(path, id).CheckStatus(200).ToJSON(target).Fetch(ctx)
	}
	if err != nil {
		interaction.EditFailure(s, i, err, "Could not fetch VATSIM data. Please try again later.")
		return false
	}
	return true
}

func SyncCommand(s *discordgo.Session, i *discordgo.InteractionCreate) {
	var ratings V2Response
	if !vatsimLookup(s, i, false, &ratings) {
		return
	}

	ratingRoles := config.GetRatingsRoles(i.GuildID)
	pilotRatingRoles := config.GetPilotRatingsRoles(i.GuildID)
	atcRole := config.GetRoleId(i.GuildID, "ATC")
	var rolesEmbed []string
	newRoles := new([]string)

	CurrentRoles := make(map[string]string)

	for _, v := range i.Member.Roles {
		CurrentRoles[v] = v
	}
	delete(CurrentRoles, atcRole)
	for _, v := range ratingRoles {
		if CurrentRoles[v.Id] == v.Id {
			delete(CurrentRoles, v.Id)
		}
		if ratings.Rating == v.RatingValue {
			CurrentRoles[v.Id] = v.Id
			role := fmt.Sprintf("<@&%s>", v.Id)
			rolesEmbed = append(rolesEmbed, role)
		}
	}
	for _, v := range pilotRatingRoles {
		if CurrentRoles[v.Id] == v.Id {
			delete(CurrentRoles, v.Id)
		}
		if ratings.PilotRating == v.RatingValue {
			CurrentRoles[v.Id] = v.Id
			role := fmt.Sprintf("<@&%s>", v.Id)
			rolesEmbed = append(rolesEmbed, role)
		}
	}
	if ratings.Rating > 1 && ratings.Rating < 12 {
		CurrentRoles[atcRole] = atcRole
		role := fmt.Sprintf("<@&%s>", atcRole)
		rolesEmbed = append(rolesEmbed, role)
	}

	for k := range CurrentRoles {
		*newRoles = append(*newRoles, k)
	}

	_, err := s.GuildMemberEdit(i.GuildID, i.Member.User.ID, &discordgo.GuildMemberParams{
		Roles: newRoles,
	})
	if err != nil {
		interaction.EditFailure(s, i, err, "Could not update your VATSIM roles.")
		return
	}

	embed := discordgo.MessageEmbed{
		Author: &discordgo.MessageEmbedAuthor{
			Name:    i.Member.Nick,
			IconURL: i.Member.User.AvatarURL(""),
		},
		Title:       "Your Roles Have Been Assigned!",
		Description: strings.Join(rolesEmbed, " "),
		Color:       3651327,
		Footer: &discordgo.MessageEmbedFooter{
			Text:    "Made by TPC Dev Team",
			IconURL: "https://static1.squarespace.com/static/614689d3918044012d2ac1b4/t/616ff36761fabc72642806e3/1634726781251/TPC_FullColor_TransparentBg_1280x1024_72dpi.png",
		},
	}

	_, err = s.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{Embeds: &[]*discordgo.MessageEmbed{&embed}})
	if err != nil {
		sentry.CaptureException(err)
	}
}
