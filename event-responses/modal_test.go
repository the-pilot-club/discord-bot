package event_responses

import (
	"strings"
	"testing"

	"github.com/bwmarrin/discordgo"
)

func TestModalValues(t *testing.T) {
	row := &discordgo.ActionsRow{Components: []discordgo.MessageComponent{&discordgo.TextInput{Value: "QA"}}}
	if v, ok := modalValues([]discordgo.MessageComponent{row}, 1); !ok || v[0] != "QA" {
		t.Fatal(v)
	}
	for _, rows := range [][]discordgo.MessageComponent{nil, {nil}, {row, row}, {&discordgo.ActionsRow{}}, {&discordgo.Button{}}, {&discordgo.ActionsRow{Components: []discordgo.MessageComponent{&discordgo.Button{}}}}} {
		if _, ok := modalValues(rows, 1); ok {
			t.Fatalf("accepted malformed rows %v", rows)
		}
	}
	if !validModalField(strings.Repeat("✈", 1024)) || validModalField(strings.Repeat("😀", 513)) {
		t.Error("embed size boundary")
	}
}
