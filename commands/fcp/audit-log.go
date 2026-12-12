package fcp

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"
	"github.com/getsentry/sentry-go"
	"github.com/the-pilot-club/tpcgo"

	"tpc-discord-bot/internal/interaction"
)

func AddAuditLogCommand(s *discordgo.Session, i *discordgo.InteractionCreate) {

	if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseDeferredChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{Flags: discordgo.MessageFlagsEphemeral},
	}); err != nil {
		sentry.CaptureException(err)
		return
	}
	fail := func(err error) {
		interaction.EditFailure(s, i, err, "FlightCrew could not confirm the audit entry. Check the member’s log before retrying.")
	}
	options := i.ApplicationCommandData().Options
	if i.Member == nil || i.Member.User == nil || len(options) != 2 ||
		options[0] == nil || options[1] == nil ||
		options[0].Type != discordgo.ApplicationCommandOptionUser || options[1].Type != discordgo.ApplicationCommandOptionString ||
		strings.TrimSpace(options[1].StringValue()) == "" {
		msg := "Choose a member and enter a non-empty audit note."
		if _, err := s.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{Content: &msg}); err != nil {
			sentry.CaptureException(err)
		}
		return
	}
	u := options[0].UserValue(nil)
	m, err := s.GuildMember(i.GuildID, u.ID)
	if err != nil {
		fail(err)
		return
	}
	fs, err := FCPSession()
	if err != nil {
		fail(err)
		return
	}
	entry := tpcgo.AuditLogEntry{UserId: u.ID, SubmittedBy: i.Member.User.ID, Text: options[1].StringValue()}
	err = submitAuditEntry(tpcgo.EndpointFCP(fs.FCPSession.Environment), fs.FCPSession.ApiKey, entry, func() error {
		_, err := fs.AddFCPUser(&tpcgo.FCPUserAdd{UserID: u.ID})
		return err
	})
	if err != nil {
		fail(err)
		return
	}
	name := m.Nick
	if name == "" {
		name = m.User.Username
	}
	embed := &discordgo.MessageEmbed{
		Author:      &discordgo.MessageEmbedAuthor{Name: name, IconURL: m.User.AvatarURL("")},
		Description: fmt.Sprintf("Audit log submitted for %s", name), Color: 3651327,
		Footer:    &discordgo.MessageEmbedFooter{Text: "Made by TPC Tech Team"},
		Timestamp: time.Now().Format(time.RFC3339),
	}
	if _, err = s.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{Embeds: &[]*discordgo.MessageEmbed{embed}}); err != nil {
		sentry.CaptureException(err)
	}
}

// tpcgo v0.1.2 still posts to the retired /users/find/{id}/audit-logs/new route.
func submitAuditEntry(baseURL, token string, entry tpcgo.AuditLogEntry, createMember func() error) error {
	if token == "" {
		return tpcgo.ErrNoKeyError
	}
	body, err := json.Marshal(entry)
	if err != nil {
		return err
	}
	client := &http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	for {
		req, err := http.NewRequest(http.MethodPost, baseURL+"/users/audit-logs/new", bytes.NewReader(body))
		if err != nil {
			return err
		}
		req.Header.Set("Authorization", token)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json")
		resp, err := client.Do(req)
		if err != nil {
			return err
		}
		var result struct {
			Entry  tpcgo.AuditLogEntry        `json:"entry"`
			Errors map[string]json.RawMessage `json:"errors"`
		}
		decodeErr := json.NewDecoder(resp.Body).Decode(&result)
		resp.Body.Close()
		if resp.StatusCode == http.StatusCreated {
			if decodeErr != nil || result.Entry != entry {
				return errors.New("FlightCrew returned an unconfirmed audit entry")
			}
			return nil
		}
		// Never replay an ambiguous write or create a member for an invalid submitter.
		if createMember != nil && resp.StatusCode == http.StatusUnprocessableEntity &&
			decodeErr == nil && len(result.Errors) == 1 && result.Errors["user_id"] != nil {
			if err := createMember(); err != nil {
				return err
			}
			createMember = nil
			continue
		}
		return fmt.Errorf("FlightCrew audit entry failed with HTTP %d", resp.StatusCode)
	}
}
