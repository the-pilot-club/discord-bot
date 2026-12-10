package config

import (
	"testing"

	"github.com/bwmarrin/discordgo"
)

const devGuild = "1148307481085358190"

func loadDev(t *testing.T) {
	t.Helper()
	cfgs, err := LoadAllServerConfig("../../configmaps")
	if err != nil {
		t.Fatalf("load configs: %v", err)
	}
	configs = cfgs
}

func TestDevConfigLeveling(t *testing.T) {
	loadDev(t)

	if got := GetBaseUrl(devGuild, "Internal API"); got != "https://api-beta.thepilotclub.org" {
		t.Errorf("Internal API baseurl = %q", got)
	}
	if !GetXpGiveEnabled(devGuild) {
		t.Error("xpgive-enabled should be true in dev")
	}
	if got := GetEmojiId(devGuild, "TPC Reaction"); got != "giveaway:1225560451279097926" {
		t.Errorf("emoji = %q", got)
	}
	if len(GetRoleRewards(devGuild)) == 0 {
		t.Error("expected role_rewards")
	}
	for _, r := range GetRoleRewards(devGuild) {
		if r.RoleID == "" || r.Level <= 0 {
			t.Errorf("bad role reward %+v", r)
		}
	}
}

func TestValidXpChannel(t *testing.T) {
	loadDev(t)

	cases := []struct {
		name string
		ch   *discordgo.Channel
		want bool
	}{
		{"by id", &discordgo.Channel{ID: "1329652194852601959", Name: "renamed"}, true},
		{"thread in xp channel", &discordgo.Channel{ID: "1", ParentID: "1329652194852601959", Type: discordgo.ChannelTypeGuildPublicThread}, true},
		{"by name fallback", &discordgo.Channel{ID: "2", Name: "XP-Channel"}, true},
		{"channel without xp", &discordgo.Channel{ID: "1148307482557554763", Name: "crew-chat"}, false},
		{"unknown channel", &discordgo.Channel{ID: "3", Name: "random"}, false},
		{"nil", nil, false},
	}
	for _, c := range cases {
		if got := ValidXpChannel(devGuild, c.ch); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

func TestBaseUrlLegacyUrlKey(t *testing.T) {
	configs = map[string]ServerConfig{"g": {BaseUrl: []BaseUrls{{Name: "Internal API", Url: "https://example.test/"}}}}
	if got := GetBaseUrl("g", "Internal API"); got != "https://example.test" {
		t.Errorf("got %q", got)
	}
}

func TestEmojiNormalization(t *testing.T) {
	for _, in := range []string{":tpc:123", "<:tpc:123>", "tpc:123"} {
		configs = map[string]ServerConfig{"g": {Emojis: []EmojiConfig{{Name: "e", Id: in}}}}
		if got := GetEmojiId("g", "e"); got != "tpc:123" {
			t.Errorf("%q -> %q", in, got)
		}
	}
}
