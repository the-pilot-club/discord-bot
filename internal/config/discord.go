package config

import (
	"errors"
	"fmt"
	"log"
	"os"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/bwmarrin/discordgo"
	"github.com/getsentry/sentry-go"

	"gopkg.in/yaml.v3"

	_ "github.com/joho/godotenv/autoload"
)

var DiscordToken = os.Getenv("BOT_TOKEN")
var SentryDSN = os.Getenv("SENTRY_DSN")
var Env = os.Getenv("GO_ENV")
var ConfigPath = os.Getenv("CONFIG_PATH")
var NinjaApiKey = os.Getenv("NINJA_API_KEY")
var FCPToken = fcpAuthorization(os.Getenv("FCP_TOKEN"))

func fcpAuthorization(token string) string {
	token = strings.TrimSpace(token)
	if token == "" || strings.HasPrefix(strings.ToLower(token), "bearer ") {
		return token
	}
	return "Bearer " + token
}

// FCPEnv selects the FCP deployment ("production" or "beta"). tpcgo returns an
// empty base URL for any other value, so default to production when unset.
var FCPEnv = resolveFCPEnv(os.Getenv("FCP_ENV"))

func resolveFCPEnv(value string) string {
	if strings.EqualFold(strings.TrimSpace(value), "beta") {
		return "beta"
	}
	return "production"
}

var CoreAPIToken = os.Getenv("INTERNAL_API_KEY")
var CoreAPIEnv = os.Getenv("CORE_API_ENV")
var RedisURL = os.Getenv("REDIS_URL")

type ServerConfig struct {
	Id                   string              `yaml:"id"`
	Name                 string              `yaml:"name"`
	XpGiveEnabled        bool                `yaml:"xpgive-enabled"`
	EventReminders       bool                `yaml:"event-reminders"`
	Roles                []RoleConfig        `yaml:"roles"`
	RatingRoles          []RatingRolesConfig `yaml:"ratings-roles"`
	PilotRoles           []RatingRolesConfig `yaml:"pilot-rating-roles"`
	Channels             []ChannelConfig     `yaml:"channels"`
	XpDisabledChannels   []ChannelReference  `yaml:"xp-disabled-channels"`
	XpDisabledCategories []ChannelReference  `yaml:"xp-disabled-categories"`
	Emojis               []EmojiConfig       `yaml:"emojis"`
	BaseUrl              []BaseUrls          `yaml:"baseurl"`
	RoleRewards          []RoleReward        `yaml:"role_rewards"`
}

type RoleConfig struct {
	Name string `yaml:"name"`
	Id   string `yaml:"id"`
}

type RatingRolesConfig struct {
	Name        string `yaml:"name"`
	RatingValue int    `yaml:"rating-value"`
	Id          string `yaml:"id"`
}

type ChannelConfig struct {
	Name string `yaml:"name"`
	Id   string `yaml:"id"`
}

// ChannelReference points at a channel or category. It can be written in the
// config either as the Discord ID or as a mapping with name
// and id, e.g.
//
//	xp-disabled-channels:
//	  - 1234567890
//	  - name: Staff Chat
//	    id: 9876543210
type ChannelReference struct {
	Name string `yaml:"name"`
	Id   string `yaml:"id"`
}

func (r *ChannelReference) UnmarshalYAML(value *yaml.Node) error {
	if value.Kind == yaml.ScalarNode {
		r.Id = value.Value
		return nil
	}
	// avoid recursing into this method when decoding the mapping form
	type rawReference ChannelReference
	var raw rawReference
	if err := value.Decode(&raw); err != nil {
		return err
	}
	*r = ChannelReference(raw)
	return nil
}

type EmojiConfig struct {
	Name string `yaml:"name"`
	Id   string `yaml:"id"`
}

type BaseUrls struct {
	Name string `yaml:"name"`
	Link string `yaml:"link"`
	URL  string `yaml:"url"`
	Key  string `yaml:"key"`
}

func (b BaseUrls) Value() string {
	if strings.TrimSpace(b.Link) != "" {
		return b.Link
	}
	return b.URL
}

type RoleReward struct {
	RoleName string `yaml:"role_name"`
	RoleID   string `yaml:"role_id"`
	Level    int    `yaml:"level"`
}

var Cfg ServerConfig

func GetXpGiveEnabled(id string) bool {
	cfg := configSnapshot()[id]
	return cfg.XpGiveEnabled
}
func EventRemindersEnabled(id string) bool {
	cfg := configSnapshot()[id]
	return cfg.EventReminders
}

func LoadAllServerConfigOrPanic(configPath string) map[string]ServerConfig {
	cfgs, err := LoadAllServerConfig(configPath)
	if err != nil {
		sentry.CaptureException(err)
		log.Print(err)
	}
	return cfgs
}

func LoadAllServerConfig(configPath string) (map[string]ServerConfig, error) {
	cfgs := make(map[string]ServerConfig, 0)
	files, err := os.ReadDir(configPath)
	if err != nil {
		sentry.CaptureException(err)
		return nil, errors.New("failed to load server configs")
	}
	for _, f := range files {
		if f.IsDir() {
			continue
		}
		name := f.Name()
		if !strings.HasSuffix(name, ".yaml") && !strings.HasSuffix(name, ".yml") {
			continue
		}
		cfg, err := LoadServerConfig(fmt.Sprintf("%s/%s", configPath, name))
		if err != nil {
			// Skip the broken file instead of dropping every server's config.
			log.Printf("skipping config %s: %v", name, err)
			continue
		}
		cfgs[cfg.Id] = *cfg
	}
	if len(cfgs) == 0 {
		return nil, errors.New("no server configs loaded")
	}
	return cfgs, nil
}

func LoadServerConfig(configPath string) (*ServerConfig, error) {
	data, err := os.ReadFile(configPath)
	if err != nil {
		sentry.CaptureException(err)
		return nil, err
	}
	var cfg ServerConfig
	err = yaml.Unmarshal(data, &cfg)
	if err != nil {
		sentry.CaptureException(err)
		return nil, err
	}
	if strings.TrimSpace(cfg.Id) == "" {
		return nil, errors.New("missing server ID")
	}
	// TODO: Validate that roles aren't duplicated
	// TODO: Validate role criteria
	log.Printf("Loaded Config for %s (%s)\n", cfg.Name, cfg.Id)
	return &cfg, nil
}

var configs = LoadAllServerConfigOrPanic(ConfigPath)
var configMu sync.RWMutex

// A published map is immutable. Reloads replace the entire snapshot.
func configSnapshot() map[string]ServerConfig {
	configMu.RLock()
	defer configMu.RUnlock()
	return configs
}
func replaceConfigs(next map[string]ServerConfig) {
	configMu.Lock()
	defer configMu.Unlock()
	configs = next
}

// AllGuildIDs returns the IDs of every guild that has a server config loaded.
// This lets cron jobs enumerate configured guilds without an open gateway session.
func AllGuildIDs() []string {
	configs := configSnapshot()
	ids := make([]string, 0, len(configs))
	for id := range configs {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

func IntervalReloadConfigs() {
	for {
		time.Sleep(5 * time.Minute)
		log.Print("Reloading server configs")
		if cfgs := LoadAllServerConfigOrPanic(ConfigPath); len(cfgs) > 0 {
			replaceConfigs(cfgs)
		} else {
			log.Print("Config reload failed, keeping previous configs")
		}
	}
}

func GetServerConfig(id string) *ServerConfig {
	cfg, ok := configSnapshot()[id]
	if !ok {
		return nil
	}
	return &cfg
}

func GetRoleId(id string, name string) string {
	cfg := configSnapshot()[id]
	var RoleId string
	for i := 0; i < len(cfg.Roles); i++ {
		if cfg.Roles[i].Name == name {
			RoleId = cfg.Roles[i].Id
		}
	}
	return RoleId
}

func GetChannelId(id string, name string) string {
	cfg := configSnapshot()[id]
	var ChannelId string
	for i := 0; i < len(cfg.Channels); i++ {
		if cfg.Channels[i].Name == name {
			ChannelId = cfg.Channels[i].Id
		}
	}
	return ChannelId
}

func GetEmojiId(id string, name string) string {
	cfg := configSnapshot()[id]
	var EmojiId string
	for i := 0; i < len(cfg.Emojis); i++ {
		if cfg.Emojis[i].Name == name {
			EmojiId = cfg.Emojis[i].Id
		}
	}
	return strings.TrimPrefix(strings.TrimSuffix(strings.TrimPrefix(EmojiId, "<"), ">"), ":")
}

func GetRoleRewards(id string) []RoleReward {
	cfg, exists := configSnapshot()[id]
	if !exists {
		return nil
	}
	return cfg.RoleRewards
}

func GetBaseUrl(id string, name string) string {
	cfg := configSnapshot()[id]
	var BaseUrl string
	for i := 0; i < len(cfg.BaseUrl); i++ {
		if cfg.BaseUrl[i].Name == name {
			BaseUrl = cfg.BaseUrl[i].Value()
		}
	}
	return strings.TrimSuffix(BaseUrl, "/")
}

func GetInternalApiKey(id string) string {
	return os.Getenv("INTERNAL_API_KEY")
}

// ValidXpChannel reports whether messages in the given channel should earn XP.
// XP is earned everywhere by default. A guild opts specific channels or whole
// categories out via xp-disabled-channels / xp-disabled-categories in its
// config. Threads inherit the state of trheir parent channel
func ValidXpChannel(guildID string, channel *discordgo.Channel, ancestors ...*discordgo.Channel) bool {
	if channel == nil {
		return false
	}

	cfg := configSnapshot()[guildID]

	for _, ch := range append([]*discordgo.Channel{channel}, ancestors...) {
		if ch == nil {
			continue
		}
		if channelMatchesRef(cfg.XpDisabledChannels, ch) || channelMatchesRef(cfg.XpDisabledCategories, ch) {
			return false
		}
		// A parent we weren't handed an object for can still be matched by ID
		if idInRefs(cfg.XpDisabledChannels, ch.ParentID) || idInRefs(cfg.XpDisabledCategories, ch.ParentID) {
			return false
		}
	}

	return true
}

// reports whether channel is named in refs, by ID or name
func channelMatchesRef(refs []ChannelReference, channel *discordgo.Channel) bool {
	if channel == nil {
		return false
	}
	normalizedName := normalizeChannelName(channel.Name)
	for _, ref := range refs {
		if ref.Id != "" && ref.Id == channel.ID {
			return true
		}
		if ref.Name != "" && normalizeChannelName(ref.Name) == normalizedName {
			return true
		}
	}
	return false
}

// idInRefs reports whether id matches the ID of any reference in refs
func idInRefs(refs []ChannelReference, id string) bool {
	if id == "" {
		return false
	}
	for _, ref := range refs {
		if ref.Id == id {
			return true
		}
	}
	return false
}

func normalizeChannelName(name string) string {
	replacer := strings.NewReplacer(" ", "-", "_", "-")
	return strings.ToLower(replacer.Replace(name))
}

func GetRatingsRoles(id string) []RatingRolesConfig {
	Cfg, _ := configSnapshot()[id]
	return Cfg.RatingRoles
}

func GetPilotRatingsRoles(id string) []RatingRolesConfig {
	Cfg, _ := configSnapshot()[id]
	return Cfg.PilotRoles
}
