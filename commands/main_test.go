package commands

import (
	"testing"

	"github.com/bwmarrin/discordgo"
)

func TestGiveawayPermissions(t *testing.T) {
	for _, name := range []string{"giveaway", "perks-giveaway", "reset-giveaway"} {
		t.Run(name, func(t *testing.T) {
			for _, cmd := range GuildCommands {
				if cmd.Name == name {
					if cmd.DefaultMemberPermissions == nil || *cmd.DefaultMemberPermissions != discordgo.PermissionAdministrator {
						t.Fatal("expected administrator permission")
					}
					return
				}
			}
			t.Fatal("missing guild command")
		})
	}
}

func TestRestrictedCommands(t *testing.T) {
	want := map[string]int64{
		"sop-post": discordgo.PermissionAdministrator, "idea-admin": discordgo.PermissionAdministrator,
		"add-log": discordgo.PermissionBanMembers,
		"givexp":  discordgo.PermissionMentionEveryone, "removexp": discordgo.PermissionMentionEveryone,
		"set-user-no-xp": discordgo.PermissionMentionEveryone, "active-threads": discordgo.PermissionMentionEveryone,
	}
	for _, cmd := range GuildCommands {
		if p, ok := want[cmd.Name]; ok {
			if cmd.DefaultMemberPermissions == nil || *cmd.DefaultMemberPermissions != p {
				t.Errorf("wrong default permission on %s", cmd.Name)
			}
			delete(want, cmd.Name)
		}
	}
	if len(want) != 0 {
		t.Errorf("missing commands: %v", want)
	}
}
