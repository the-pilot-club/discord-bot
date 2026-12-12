package controllers

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestParseUserStats(t *testing.T) {
	stats, err := parseUserStats(map[string]interface{}{
		"level":        float64(3),
		"xp":           "45",
		"totalXp":      int64(1445),
		"messageCount": 27,
		"noXp":         "true",
	})
	if err != nil {
		t.Fatalf("parseUserStats returned an error: %v", err)
	}

	if stats.Level != 3 || stats.CurrentXp != 45 || stats.TotalXp != 1445 || stats.MessageCount != 27 || !stats.NoXp {
		t.Fatalf("parseUserStats returned unexpected stats: %+v", stats)
	}
}

func TestParseUserStatsRequiresProgressFields(t *testing.T) {
	_, err := parseUserStats(map[string]interface{}{
		"level":        1,
		"xp":           2,
		"messageCount": 3,
	})
	if err == nil {
		t.Fatal("parseUserStats returned no error for a missing totalXp field")
	}
	if !strings.Contains(err.Error(), `"totalXp"`) {
		t.Fatalf("parseUserStats error did not identify totalXp: %v", err)
	}
}

func TestLeaderboardUserDecode(t *testing.T) {
	cases := map[string]int64{
		`{"messageLastSent":"1733140000000","level":3,"totalXp":500}`: 1733140000000,
		`{"messageLastSent":1733140000000,"level":3,"totalXp":500}`:   1733140000000,
		`{"messageLastSent":null,"level":null,"totalXp":500}`:         0,
		`{"totalXp":500}`: 0,
	}
	for in, want := range cases {
		var raw map[string]interface{}
		if err := json.Unmarshal([]byte(in), &raw); err != nil {
			t.Fatalf("%s: %v", in, err)
		}
		u, err := parseUserStats(raw)
		if err != nil {
			t.Fatal(err)
		}
		if u.MessageLastSent != want || u.TotalXp != 500 {
			t.Errorf("%s: got %+v", in, u)
		}
	}
}

func TestLookupErrorContaining404IsNotMissingMember(t *testing.T) {
	_, found, err := (&LeaderboardController{}).FindUserStats("member", "missing-guild-404")
	if err == nil || found {
		t.Fatalf("configuration failure treated as missing member: found=%v err=%v", found, err)
	}
}

func TestLeaderboardHTTPFailures(t *testing.T) {
	old := leaderboardClient
	t.Cleanup(func() { leaderboardClient = old })
	leaderboardClient = &http.Client{Timeout: 100 * time.Millisecond}
	t.Setenv("INTERNAL_API_KEY", "fake")
	for _, code := range []int{401, 403, 404, 429, 500, 503, 504, 0} {
		t.Run(strconv.Itoa(code), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if code == 0 {
					<-r.Context().Done()
					return
				}
				w.WriteHeader(code)
			}))
			defer server.Close()
			_, err := (&LeaderboardController{}).sendRequest("GET", server.URL+"/404", nil, "test")
			if err == nil || errors.Is(err, ErrNotFound) != (code == 404) {
				t.Fatalf("status %d: %v", code, err)
			}
		})
	}
}
