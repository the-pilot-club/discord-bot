package controllers

import (
	"encoding/json"
	"testing"
)

func TestLeaderboardUserDecode(t *testing.T) {
	cases := map[string]int64{
		`{"messageLastSent":"1733140000000","level":3,"totalXp":500}`: 1733140000000,
		`{"messageLastSent":1733140000000,"level":3,"totalXp":500}`:   1733140000000,
		`{"messageLastSent":null,"level":null,"totalXp":500}`:         0,
		`{"totalXp":500}`: 0,
	}
	for in, want := range cases {
		var u LeaderboardUser
		if err := json.Unmarshal([]byte(in), &u); err != nil {
			t.Fatalf("%s: %v", in, err)
		}
		if int64(u.MessageLastSent) != want || u.TotalXp != 500 {
			t.Errorf("%s: got %+v", in, u)
		}
	}
}

func TestXpUpdateOmitsOptionalFields(t *testing.T) {
	b, _ := json.Marshal(XpUpdate{Level: 1, Xp: 2, TotalXp: 102, LevelXp: 155})
	want := `{"level":1,"xp":2,"totalXp":102,"levelXp":155}`
	if string(b) != want {
		t.Errorf("got %s, want %s", b, want)
	}
}
