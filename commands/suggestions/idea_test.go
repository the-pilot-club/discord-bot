package suggestions

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPatchIdeaReadsSavedDiscordIDs(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/suggestions/19" {
			t.Errorf("unexpected path %s", r.URL.Path)
		}
		switch r.Method {
		case http.MethodPatch:
			fmt.Fprint(w, `{"id":"19","statusId":1,"messageId":null,"channelId":null}`)
		case http.MethodGet:
			fmt.Fprint(w, `{"id":"19","statusId":1,"messageId":"123","channelId":"456","ideaText":"test"}`)
		default:
			t.Errorf("unexpected method %s", r.Method)
		}
	}))
	defer server.Close()
	t.Setenv("INTERNAL_API_BASE_URL", server.URL)
	t.Setenv("INTERNAL_API_KEY", "test")
	status := 1
	idea, err := (&ideaAPIClient{}).patchIdea("test", 19, updateIdeaRequest{StatusID: &status})
	if err != nil {
		t.Fatal(err)
	}
	if idea.MessageID != "123" || idea.ChannelID != "456" || idea.IdeaText != "test" {
		t.Fatalf("incomplete idea: %+v", idea)
	}
}
