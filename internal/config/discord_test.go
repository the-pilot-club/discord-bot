package config

import (
	"os"
	"path/filepath"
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
	previous := configs
	t.Cleanup(func() { configs = previous })
	loadDev(t)

	if got := GetBaseUrl(devGuild, "Internal API"); got != "https://api.ejsteiner.com" {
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

func TestXpExclusions(t *testing.T) {
	previous := configs
	t.Cleanup(func() { configs = previous })
	loadDev(t)
	if !ValidXpChannel(devGuild, &discordgo.Channel{Name: "crew-chat"}) || ValidXpChannel(devGuild, &discordgo.Channel{ParentID: "1148307484939919414"}) || ValidXpChannel(devGuild, &discordgo.Channel{Name: "thread"}, &discordgo.Channel{Name: "TRAINING-STAFF"}) {
		t.Fatal("unexpected XP channel eligibility")
	}
}

func TestBaseUrlLegacyUrlKey(t *testing.T) {
	previous := configs
	t.Cleanup(func() { configs = previous })
	configs = map[string]ServerConfig{"g": {BaseUrl: []BaseUrls{{Name: "Internal API", URL: "https://example.test/"}}}}
	if got := GetBaseUrl("g", "Internal API"); got != "https://example.test" {
		t.Errorf("got %q", got)
	}
}

func TestEmojiNormalization(t *testing.T) {
	previous := configs
	t.Cleanup(func() { configs = previous })
	for _, in := range []string{":tpc:123", "<:tpc:123>", "tpc:123"} {
		configs = map[string]ServerConfig{"g": {Emojis: []EmojiConfig{{Name: "e", Id: in}}}}
		if got := GetEmojiId("g", "e"); got != "tpc:123" {
			t.Errorf("%q -> %q", in, got)
		}
	}
}

func TestSkipBrokenConfigs(t *testing.T) {
	dir := t.TempDir()
	for name, data := range map[string]string{"broken.yaml": "[", "ignored.txt": "id: ignored", "good.yml": "id: valid"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	cfgs, err := LoadAllServerConfig(dir)
	if err != nil || len(cfgs) != 1 || cfgs["valid"].Id != "valid" {
		t.Fatalf("%v %v", cfgs, err)
	}
}

func TestFCPAuthorization(t *testing.T) {
	for input, want := range map[string]string{"": "", "  secret  ": "Bearer secret", "Bearer secret": "Bearer secret", "bearer secret": "bearer secret"} {
		if got := fcpAuthorization(input); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}

func TestConcurrentConfigReload(t *testing.T) {
	previous := configSnapshot()
	defer replaceConfigs(previous)
	next := map[string]ServerConfig{"g": {XpGiveEnabled: true}}
	done := make(chan struct{})
	go func() {
		defer close(done)
		for range 1000 {
			replaceConfigs(next)
			replaceConfigs(previous)
		}
	}()
	for range 1000 {
		AllGuildIDs()
		GetRoleId("g", "role")
		GetXpGiveEnabled("g")
	}
	<-done
}
