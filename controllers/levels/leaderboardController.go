package controllers

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/getsentry/sentry-go"

	"tpc-discord-bot/internal/config"
)

// ErrUserNotFound is returned by FindUser when the API responds with 404.
var ErrUserNotFound = errors.New("leaderboard user not found")

var httpClient = &http.Client{Timeout: 10 * time.Second}

type LeaderboardController struct{}

// LeaderboardUser is a leaderboard record as returned by the internal API.
//
// TotalXp is the source of truth. Level, Xp (progress into the current level)
// and LevelXp (XP needed to go from the current level to the next) are all
// derived from TotalXp and stored only so the API/website can display them.
type LeaderboardUser struct {
	GuildID         string    `json:"guildId"`
	UserID          string    `json:"userId"`
	MessageCount    int       `json:"messageCount"`
	Xp              int       `json:"xp"`
	TotalXp         int       `json:"totalXp"`
	LevelXp         int       `json:"levelXp"`
	Level           int       `json:"level"`
	Rank            int       `json:"rank"`
	NoXp            bool      `json:"noXp"`
	MessageLastSent FlexInt64 `json:"messageLastSent"`
}

// XpUpdate holds the XP-related fields written back to the API.
// MessageCount and MessageLastSent are only sent when non-nil, so admin
// adjustments don't count as a message or put the user on cooldown.
type XpUpdate struct {
	Level           int    `json:"level"`
	Xp              int    `json:"xp"`
	TotalXp         int    `json:"totalXp"`
	LevelXp         int    `json:"levelXp"`
	MessageCount    *int   `json:"messageCount,omitempty"`
	MessageLastSent *int64 `json:"messageLastSent,omitempty"`
}

// FlexInt64 accepts a JSON number, a numeric string, or null.
type FlexInt64 int64

func (f *FlexInt64) UnmarshalJSON(b []byte) error {
	s := strings.Trim(strings.TrimSpace(string(b)), `"`)
	if s == "" || s == "null" {
		*f = 0
		return nil
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return fmt.Errorf("messageLastSent: %w", err)
	}
	*f = FlexInt64(v)
	return nil
}

func (c *LeaderboardController) userUrl(id, guildId string) string {
	return fmt.Sprintf("%s/discord/leaderboard/users/%s", config.GetBaseUrl(guildId, "Internal API"), id)
}

func (c *LeaderboardController) FindUser(id string, guildId string) (*LeaderboardUser, error) {
	url := fmt.Sprintf("%s/discord/leaderboard/users/find/%s", config.GetBaseUrl(guildId, "Internal API"), id)
	body, err := c.sendRequest("GET", url, nil, guildId)
	if err != nil {
		if !errors.Is(err, ErrUserNotFound) {
			sentry.CaptureException(err)
		}
		return nil, err
	}

	var user LeaderboardUser
	if err := json.Unmarshal(body, &user); err != nil {
		sentry.CaptureException(err)
		return nil, err
	}
	return &user, nil
}

func (c *LeaderboardController) AddUser(userId, guildId string, initial XpUpdate) error {
	url := fmt.Sprintf("%s/discord/leaderboard/users/create", config.GetBaseUrl(guildId, "Internal API"))
	data := LeaderboardUser{
		GuildID:      guildId,
		UserID:       userId,
		MessageCount: 1,
		Xp:           initial.Xp,
		TotalXp:      initial.TotalXp,
		LevelXp:      initial.LevelXp,
		Level:        initial.Level,
	}
	if initial.MessageLastSent != nil {
		data.MessageLastSent = FlexInt64(*initial.MessageLastSent)
	}
	_, err := c.sendRequest("POST", url, data, guildId)
	return err
}

// UpdateUserRole stores the highest level-reward role the user holds ("" for none).
func (c *LeaderboardController) UpdateUserRole(id, roleId string, guildId string) error {
	_, err := c.sendRequest("PATCH", c.userUrl(id, guildId), map[string]string{"roleId": roleId}, guildId)
	return err
}

// UpdateUserXp writes level/XP state for a user.
func (c *LeaderboardController) UpdateUserXp(id string, update XpUpdate, guildId string) error {
	_, err := c.sendRequest("PATCH", c.userUrl(id, guildId), update, guildId)
	return err
}

func (c *LeaderboardController) NoUserXp(id string, xp bool, guildId string) error {
	_, err := c.sendRequest("PATCH", c.userUrl(id, guildId), map[string]bool{"noXp": xp}, guildId)
	return err
}

// sendRequest performs the HTTP request and returns the response body.
func (c *LeaderboardController) sendRequest(method, url string, body interface{}, guildId string) ([]byte, error) {
	if strings.HasPrefix(url, "/") {
		return nil, fmt.Errorf("no 'Internal API' baseurl configured for guild %s", guildId)
	}

	var bodyReader io.Reader
	if body != nil {
		jsonData, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		bodyReader = bytes.NewBuffer(jsonData)
	}

	req, err := http.NewRequest(method, url, bodyReader)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "TPCDiscordBot")
	req.Header.Set("X-API-Key", config.GetInternalApiKey(guildId))

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode == http.StatusNotFound {
		return nil, ErrUserNotFound
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("%s %s failed with status: %d", method, url, resp.StatusCode)
	}

	return respBody, nil
}
