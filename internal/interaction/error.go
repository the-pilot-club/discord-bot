package interaction

import (
	"github.com/bwmarrin/discordgo"
	"github.com/getsentry/sentry-go"
)

// Fail acknowledges a failed operation before an initial response has been sent.
func Fail(s *discordgo.Session, i *discordgo.InteractionCreate, cause error, message string) {
	sentry.CaptureException(cause)
	Reject(s, i, message)
}

// EditFailure completes a deferred response after a failed operation.
func EditFailure(s *discordgo.Session, i *discordgo.InteractionCreate, cause error, message string) {
	sentry.CaptureException(cause)
	if _, err := s.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{Content: &message}); err != nil {
		sentry.CaptureException(err)
	}
}

func Reject(s *discordgo.Session, i *discordgo.InteractionCreate, message string) {
	if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{Content: message, Flags: discordgo.MessageFlagsEphemeral},
	}); err != nil {
		sentry.CaptureException(err)
	}
}
