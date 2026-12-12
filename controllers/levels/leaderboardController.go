package controllers

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/getsentry/sentry-go"

	"tpc-discord-bot/internal/config"
)

type LeaderboardController struct{}

var ErrNotFound = errors.New("leaderboard resource not found")

var leaderboardClient = &http.Client{Timeout: 10 * time.Second}

type UserStats struct {
	MessageLastSent int64
	Level           int
	CurrentXp       int
	TotalXp         int
	MessageCount    int
	NoXp            bool
}

type LeaderboardPage struct {
	TotalCount int                      `json:"totalCount"`
	PageCount  int                      `json:"pageCount"`
	Items      []map[string]interface{} `json:"items"`
}

type UserCreate struct {
	GuildID         string `json:"guildId"`
	UserID          string `json:"userId"`
	MessageCount    int    `json:"messageCount"`
	Xp              int    `json:"xp"`
	TotalXp         int    `json:"totalXp"`
	LevelXp         int    `json:"levelXp"`
	Level           int    `json:"level"`
	Rank            int    `json:"rank"`
	NoXp            bool   `json:"noXp"`
	MessageLastSent int64  `json:"messageLastSent"`
}

func (c *LeaderboardController) FindUser(id string, guildId string) (map[string]interface{}, error) {
	url := fmt.Sprintf("%s/discord/leaderboard/users/find/%s", config.GetBaseUrl(guildId, "Internal API"), id)
	resp, err := c.sendRequest("GET", url, nil, guildId)
	if err != nil {
		sentry.CaptureException(err)
		return nil, err
	}
	defer closeResponseBody(resp)

	var result map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&result)
	return result, err
}

func (c *LeaderboardController) FindUserStats(id, guildID string) (*UserStats, bool, error) {
	user, err := c.FindUser(id, guildID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, false, nil
		}
		return nil, false, err
	}

	stats, err := parseUserStats(user)
	if err != nil {
		return nil, true, err
	}

	return stats, true, nil
}

func parseUserStats(user map[string]interface{}) (*UserStats, error) {
	level, err := optionalStat(user, "level")
	if err != nil {
		return nil, err
	}

	currentXp, err := optionalStat(user, "xp")
	if err != nil {
		return nil, err
	}

	totalXp, err := leaderboardInt(user, "totalXp")
	if err != nil {
		return nil, err
	}

	messageCount, err := optionalStat(user, "messageCount")
	if err != nil {
		return nil, err
	}

	lastSent, err := optionalStat(user, "messageLastSent")
	if err != nil {
		return nil, err
	}
	return &UserStats{MessageLastSent: int64(lastSent),
		Level:        level,
		CurrentXp:    currentXp,
		TotalXp:      totalXp,
		MessageCount: messageCount,
		NoXp:         leaderboardOptionalBool(user["noXp"]),
	}, nil
}

func optionalStat(user map[string]interface{}, key string) (int, error) {
	if user[key] == nil {
		return 0, nil
	}
	return leaderboardInt(user, key)
}

func leaderboardInt(user map[string]interface{}, key string) (int, error) {
	value, ok := user[key]
	if !ok || value == nil {
		return 0, fmt.Errorf("leaderboard field %q missing", key)
	}

	switch v := value.(type) {
	case float64:
		return int(v), nil
	case int:
		return v, nil
	case int64:
		return int(v), nil
	case string:
		i, err := strconv.Atoi(v)
		if err != nil {
			return 0, fmt.Errorf("leaderboard field %q is not numeric: %w", key, err)
		}
		return i, nil
	default:
		return 0, fmt.Errorf("leaderboard field %q has unsupported type %T", key, value)
	}
}

func leaderboardOptionalBool(value interface{}) bool {
	switch v := value.(type) {
	case bool:
		return v
	case string:
		parsed, err := strconv.ParseBool(v)
		return err == nil && parsed
	default:
		return false
	}
}

func (c *LeaderboardController) FindLeaderboardUsers(guildId string, offset, limit int) (*LeaderboardPage, error) {
	url := fmt.Sprintf("%s/discord/leaderboard/users?offset=%d&limit=%d", config.GetBaseUrl(guildId, "Internal API"), offset, limit)
	resp, err := c.sendRequest("GET", url, nil, guildId)
	if err != nil {
		sentry.CaptureException(err)
		return nil, err
	}
	defer closeResponseBody(resp)

	var result LeaderboardPage
	err = json.NewDecoder(resp.Body).Decode(&result)
	return &result, err
}

func (c *LeaderboardController) AddUser(userId, guildId string) error {
	xpPerMessage := rand.Intn(15) + 10
	data := UserCreate{
		GuildID:         guildId,
		UserID:          userId,
		MessageCount:    1,
		Xp:              xpPerMessage,
		TotalXp:         xpPerMessage,
		LevelXp:         0,
		Level:           0,
		Rank:            0,
		NoXp:            false,
		MessageLastSent: time.Now().UnixMilli(),
	}
	return c.CreateUserRecord(data, guildId)
}

func (c *LeaderboardController) CreateUserRecord(data UserCreate, guildId string) error {
	url := fmt.Sprintf("%s/discord/leaderboard/users/create", config.GetBaseUrl(guildId, "Internal API"))
	resp, err := c.sendRequest("POST", url, data, guildId)
	closeResponseBody(resp)
	return err
}

func (c *LeaderboardController) UpdateUserRole(id, roleId string, guildId string) error {
	url := fmt.Sprintf("%s/discord/leaderboard/users/%s", config.GetBaseUrl(guildId, "Internal API"), id)
	data := map[string]string{"roleId": roleId}
	resp, err := c.sendRequest("PATCH", url, data, guildId)
	closeResponseBody(resp)
	return err
}

func (c *LeaderboardController) UpdateUserLevel(id string, level, messageCount, xp, levelXp int, guildId string) error {
	url := fmt.Sprintf("%s/discord/leaderboard/users/%s", config.GetBaseUrl(guildId, "Internal API"), id)
	data := map[string]interface{}{
		"level":        level,
		"userId":       id,
		"messageCount": messageCount,
		"xp":           xp,
		"levelXp":      levelXp,
	}
	resp, err := c.sendRequest("PATCH", url, data, guildId)
	closeResponseBody(resp)
	return err
}

func (c *LeaderboardController) UpdateUserPoints(id string, level, messageCount, xp, totalXp, levelXp int, messageLastSent int64, guildId string) error {
	url := fmt.Sprintf("%s/discord/leaderboard/users/%s", config.GetBaseUrl(guildId, "Internal API"), id)
	data := map[string]interface{}{
		"level":           level,
		"messageCount":    messageCount,
		"xp":              xp,
		"totalXp":         totalXp,
		"levelXp":         levelXp,
		"messageLastSent": messageLastSent,
	}
	resp, err := c.sendRequest("PATCH", url, data, guildId)
	closeResponseBody(resp)
	return err
}

func (c *LeaderboardController) AddXp(id string, xp, totalXp, level, levelXp int, guildId string) error {
	return c.UpdateUserXpState(id, level, xp, totalXp, levelXp, guildId)
}

func (c *LeaderboardController) UpdateUserXpState(id string, level, xp, totalXp, levelXp int, guildId string) error {
	url := fmt.Sprintf("%s/discord/leaderboard/users/%s", config.GetBaseUrl(guildId, "Internal API"), id)
	data := map[string]interface{}{
		"level":   level,
		"xp":      xp,
		"totalXp": totalXp,
		"levelXp": levelXp,
	}
	resp, err := c.sendRequest("PATCH", url, data, guildId)
	closeResponseBody(resp)
	return err
}

func (c *LeaderboardController) NoUserXp(id string, xp bool, guildId string) error {
	url := fmt.Sprintf("%s/discord/leaderboard/users/%s", config.GetBaseUrl(guildId, "Internal API"), id)
	data := map[string]bool{"noXp": xp}
	resp, err := c.sendRequest("PATCH", url, data, guildId)
	closeResponseBody(resp)
	return err
}

func closeResponseBody(resp *http.Response) {
	if resp == nil || resp.Body == nil {
		return
	}

	_, _ = io.Copy(io.Discard, resp.Body)
	_ = resp.Body.Close()
}

// Helper function to handle HTTP requests
func (c *LeaderboardController) sendRequest(method, url string, body interface{}, guildId string) (*http.Response, error) {
	if strings.HasPrefix(url, "/") {
		return nil, fmt.Errorf("no Internal API base URL configured for guild %s", guildId)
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

	// Set headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "TPCDiscordBot")
	req.Header.Set("X-API-Key", config.GetInternalApiKey(guildId))

	resp, err := leaderboardClient.Do(req)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode >= 400 {
		closeResponseBody(resp)
		if resp.StatusCode == http.StatusNotFound {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("request failed with status: %d", resp.StatusCode)
	}

	return resp, nil
}
