package charters

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/bwmarrin/discordgo"
)

type transportFunc func(*http.Request) (*http.Response, error)

func (f transportFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestMissingRoleFailsClosed(t *testing.T) {
	s, _ := discordgo.New("Bot test")
	replies := 0
	s.Client.Transport = transportFunc(func(r *http.Request) (*http.Response, error) {
		var reply discordgo.InteractionResponse
		if err := json.NewDecoder(r.Body).Decode(&reply); err != nil {
			t.Fatal(err)
		}
		if reply.Type != discordgo.InteractionResponseChannelMessageWithSource || reply.Data.Flags&discordgo.MessageFlagsEphemeral == 0 {
			t.Fatalf("expected private denial, got %+v", reply)
		}
		replies++
		return &http.Response{StatusCode: 204, Body: io.NopCloser(strings.NewReader("")), Header: http.Header{}}, nil
	})
	for _, member := range []*discordgo.Member{nil, {User: &discordgo.User{ID: "user"}, Roles: []string{"other"}}} {
		i := &discordgo.InteractionCreate{Interaction: &discordgo.Interaction{ID: "1", GuildID: "unconfigured", Member: member, Token: "test"}}
		SendChartersAircraftRequestModal(s, i)
		SendChartersJoinRequest(s, i)
		SendFerryRequestModal(s, i)
	}
	if replies != 6 {
		t.Fatalf("got %d replies", replies)
	}
}
