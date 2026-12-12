package event_responses

import (
	"fmt"
	"time"
	"unicode/utf16"

	"github.com/bwmarrin/discordgo"

	"tpc-discord-bot/commands/charters"
	"tpc-discord-bot/internal/config"
	"tpc-discord-bot/internal/interaction"
)

func TrainingRequestModal(s *discordgo.Session, i *discordgo.InteractionCreate) {

	values, ok := modalValues(i.ModalSubmitData().Components, 4)
	if !ok || i.Member == nil || i.Member.User == nil {
		interaction.Reject(s, i, "This form is incomplete. Please reopen it.")
		return
	}
	name := values[0]
	cid := values[1]
	crs := values[2]
	timee := values[3]

	embed := &discordgo.MessageEmbed{
		Author: &discordgo.MessageEmbedAuthor{
			Name:    i.Member.Nick,
			IconURL: i.Member.User.AvatarURL("64"),
		},
		Title: "Adhoc Training Request",
		Color: 3651327,
		Fields: []*discordgo.MessageEmbedField{
			{
				Name:  "Details",
				Value: fmt.Sprintf("> **Full Name:** %v \n> **VATSIM CID:** %v \n> **Course In Progress:** %v \n> **Availability Today:** %v", name, cid, crs, timee),
			},
		},
	}

	if !validModalField(embed.Fields[0].Value) {
		interaction.Reject(s, i, "Your answers are too long to post. Please shorten them and try again.")
		return
	}
	message := &discordgo.MessageSend{Embeds: []*discordgo.MessageEmbed{embed}}

	_, err := s.ChannelMessageSendComplex(config.GetChannelId(i.GuildID, "Training Request"), message)
	if err != nil {
		interaction.Fail(s, i, err, "Could not submit your training request.")
		return
	}

	content := fmt.Sprintf("Thank you for submitting an Ad Hoc training request for %v. Please note, requests may or may not be honored, and are deleted every 24h.", timee)
	response := &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: content,
			Flags:   discordgo.MessageFlagsEphemeral,
		},
	}
	err = s.InteractionRespond(i.Interaction, response)
	if err != nil {
		return
	}
}

func ChartersAircaftRequestModal(s *discordgo.Session, i *discordgo.InteractionCreate) {
	if !charters.RequirePilot(s, i) {
		return
	}
	values, ok := modalValues(i.ModalSubmitData().Components, 5)
	if !ok || i.Member == nil || i.Member.User == nil {
		interaction.Reject(s, i, "This form is incomplete. Please reopen it.")
		return
	}
	AirlineCode := values[0]
	AircraftType := values[1]
	SeatingConfig := values[2]
	StartLocation := values[3]
	TailNumber := values[4]

	var Details string

	if TailNumber != "" {
		Details += fmt.Sprintf("> **TPC Charters User:** <@%v>\n> **Airline Code:** %v\n> **Aircraft Type:** %v\n> **Tail Number:** %v\n> **Seating Configuration:** %v\n> **Starting Location:** %v", i.Member.User.ID, AirlineCode, AircraftType, TailNumber, SeatingConfig, StartLocation)

	} else {
		Details += fmt.Sprintf("> **TPC Charters User:** <@%v>\n> **Airline Code:** %v\n> **Aircraft Type:** %v\n> **Seating Configuration:** %v\n> **Starting Location:** %v", i.Member.User.ID, AirlineCode, AircraftType, SeatingConfig, StartLocation)

	}

	embed := &discordgo.MessageEmbed{
		Author: &discordgo.MessageEmbedAuthor{
			Name:    i.Member.Nick,
			IconURL: i.Member.User.AvatarURL("64"),
		},
		Title: "New Aircraft Request",
		Color: 3651327,
		Fields: []*discordgo.MessageEmbedField{
			{
				Name:  "Aircraft Details",
				Value: Details,
			},
		},
		Timestamp: time.Now().Format(time.RFC3339),
		Footer: &discordgo.MessageEmbedFooter{
			Text:    "Made by the TPC Tech Team",
			IconURL: "https://cdn.thepilotclub.org/discord-bot/tpc-logo.png",
		},
	}

	if !validModalField(embed.Fields[0].Value) {
		interaction.Reject(s, i, "Your answers are too long to post. Please shorten them and try again.")
		return
	}
	message := &discordgo.MessageSend{Content: fmt.Sprintf("<@&%v>", config.GetRoleId(i.GuildID, "Charters Managers")), Embeds: []*discordgo.MessageEmbed{embed}}

	_, err := s.ChannelMessageSendComplex(config.GetChannelId(i.GuildID, "Charters Requests"), message)
	if err != nil {
		interaction.Fail(s, i, err, "Could not submit your request.")
		return
	}

	content := fmt.Sprintf("Thank you for submitting an aircraft request for TPC Charters. You can view your request here: <#%v>", config.GetChannelId(i.GuildID, "Charters Requests"))
	response := &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: content,
			Flags:   discordgo.MessageFlagsEphemeral,
		},
	}
	err = s.InteractionRespond(i.Interaction, response)
	if err != nil {
		return
	}
}

func ChartersFerryRequestModal(s *discordgo.Session, i *discordgo.InteractionCreate) {
	if !charters.RequirePilot(s, i) {
		return
	}
	values, ok := modalValues(i.ModalSubmitData().Components, 3)
	if !ok || i.Member == nil || i.Member.User == nil {
		interaction.Reject(s, i, "This form is incomplete. Please reopen it.")
		return
	}
	Aircraft := values[0]
	Start := values[1]
	End := values[2]

	var Details string

	Details += fmt.Sprintf("> **TPC Charters User:** <@%v>\n> **Registration Number:** %v\n> **Starting Location:** %v\n> **Ending Location:** %v", i.Member.User.ID, Aircraft, Start, End)

	embed := &discordgo.MessageEmbed{
		Author: &discordgo.MessageEmbedAuthor{
			Name:    i.Member.Nick,
			IconURL: i.Member.User.AvatarURL("64"),
		},
		Title: "New Ferry Request",
		Color: 3651327,
		Fields: []*discordgo.MessageEmbedField{
			{
				Name:  "Aircraft Details",
				Value: Details,
			},
		},
		Timestamp: time.Now().Format(time.RFC3339),
		Footer: &discordgo.MessageEmbedFooter{
			Text:    "Made by the TPC Tech Team",
			IconURL: "https://cdn.thepilotclub.org/discord-bot/tpc-logo.png",
		},
	}

	if !validModalField(embed.Fields[0].Value) {
		interaction.Reject(s, i, "Your answers are too long to post. Please shorten them and try again.")
		return
	}
	message := &discordgo.MessageSend{Content: fmt.Sprintf("<@&%v>", config.GetRoleId(i.GuildID, "Charters Managers")), Embeds: []*discordgo.MessageEmbed{embed}}

	_, err := s.ChannelMessageSendComplex(config.GetChannelId(i.GuildID, "Charters Requests"), message)
	if err != nil {
		interaction.Fail(s, i, err, "Could not submit your request.")
		return
	}

	content := fmt.Sprintf("Thank you for submitting a ferry request for TPC Charters. You can view your request here: <#%v>", config.GetChannelId(i.GuildID, "Charters Requests"))
	response := &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: content,
			Flags:   discordgo.MessageFlagsEphemeral,
		},
	}
	err = s.InteractionRespond(i.Interaction, response)
	if err != nil {
		return
	}
}

func ChartersJoinModal(s *discordgo.Session, i *discordgo.InteractionCreate) {
	if !charters.RequirePilot(s, i) {
		return
	}
	values, ok := modalValues(i.ModalSubmitData().Components, 4)
	if !ok || i.Member == nil || i.Member.User == nil {
		interaction.Reject(s, i, "This form is incomplete. Please reopen it.")
		return
	}
	AirlineCode := values[0]
	HomeBase := values[1]
	AircraftType := values[2]
	SeatingConfig := values[3]

	var Details string

	Details += fmt.Sprintf("> **TPC Charters User:** <@%v>\n> **Airline Code:** %v\n> **Home Base:** %v\n> **Aircraft Type Requested:** %v\n> **Seating Config:** %v", i.Member.User.ID, AirlineCode, HomeBase, AircraftType, SeatingConfig)

	embed := &discordgo.MessageEmbed{
		Author: &discordgo.MessageEmbedAuthor{
			Name:    i.Member.Nick,
			IconURL: i.Member.User.AvatarURL("64"),
		},
		Title: "New Join Request",
		Color: 3651327,
		Fields: []*discordgo.MessageEmbedField{
			{
				Name:  "Details",
				Value: Details,
			},
		},
		Timestamp: time.Now().Format(time.RFC3339),
		Footer: &discordgo.MessageEmbedFooter{
			Text:    "Made by the TPC Tech Team",
			IconURL: "https://cdn.thepilotclub.org/discord-bot/tpc-logo.png",
		},
	}

	if !validModalField(embed.Fields[0].Value) {
		interaction.Reject(s, i, "Your answers are too long to post. Please shorten them and try again.")
		return
	}
	message := &discordgo.MessageSend{Content: fmt.Sprintf("<@&%v>", config.GetRoleId(i.GuildID, "Charters Managers")), Embeds: []*discordgo.MessageEmbed{embed}}

	_, err := s.ChannelMessageSendComplex(config.GetChannelId(i.GuildID, "Charters Requests"), message)
	if err != nil {
		interaction.Fail(s, i, err, "Could not submit your request.")
		return
	}

	content := fmt.Sprintf("Thank you for submitting a join request for TPC Charters. You can view your request here: <#%v>", config.GetChannelId(i.GuildID, "Charters Requests"))
	response := &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: content,
			Flags:   discordgo.MessageFlagsEphemeral,
		},
	}
	err = s.InteractionRespond(i.Interaction, response)
	if err != nil {
		return
	}
}

func validModalField(text string) bool { return len(utf16.Encode([]rune(text))) <= 1024 }

func modalValues(rows []discordgo.MessageComponent, count int) ([]string, bool) {
	if len(rows) != count {
		return nil, false
	}
	values := make([]string, count)

	for k, row := range rows {
		r, ok := row.(*discordgo.ActionsRow)
		if !ok || r == nil || len(r.Components) != 1 {
			return nil, false
		}
		input, ok := r.Components[0].(*discordgo.TextInput)
		if !ok || input == nil {
			return nil, false
		}

		values[k] = input.Value
	}
	return values, true
}
