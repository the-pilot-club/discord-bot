package fcp

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/the-pilot-club/tpcgo"
)

func TestSubmitAuditEntry(t *testing.T) {
	entry := tpcgo.AuditLogEntry{UserId: "123", SubmittedBy: "456", Text: "QA ✈"}
	const confirmed = `{"success":"Log Submitted","entry":{"user_id":"123","submitted_by":"456","text":"QA ✈"}}`
	const missing = `{"errors":{"user_id":["unknown member"]}}`
	for _, tc := range []struct {
		name           string
		status         int
		body           string
		retry, success bool
	}{
		{"created", 201, confirmed, false, true},
		{"missing target", 422, missing, true, true},
		{"missing submitter", 422, `{"errors":{"submitted_by":["unknown"]}}`, false, false},
		{"invalid text", 422, `{"errors":{"text":["invalid"]}}`, false, false},
		{"mixed errors", 422, `{"errors":{"user_id":["unknown"],"submitted_by":["unknown"]}}`, false, false},
		{"unconfirmed", 201, `{"entry":{"user_id":"999"}}`, false, false},
		{"invalid response", 201, "<html>", false, false},
		{"expired token", 401, "", false, false},
		{"retired", 410, "", false, false},
		{"rate limited", 429, "", false, false},
		{"server error", 503, "", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != "POST" || r.URL.Path != "/api/users/audit-logs/new" || r.Header.Get("Authorization") != "Bearer test" || r.Header.Get("Content-Type") != "application/json" {
					t.Error("incorrect FlightCrew request")
				}
				var got tpcgo.AuditLogEntry
				if err := json.NewDecoder(r.Body).Decode(&got); err != nil || got != entry {
					t.Errorf("wrong entry: %+v %v", got, err)
				}
				if calls.Add(1) == 2 && tc.retry {
					w.WriteHeader(201)
					fmt.Fprint(w, confirmed)
					return
				}
				w.WriteHeader(tc.status)
				fmt.Fprint(w, tc.body)
			}))
			defer server.Close()
			creates := 0
			err := submitAuditEntry(server.URL+"/api", "Bearer test", entry, func() error { creates++; return nil })
			expected := 0
			if tc.retry {
				expected = 1
			}
			if (err == nil) != tc.success || creates != expected || int(calls.Load()) != 1+expected {
				t.Fatalf("requests=%d creates=%d error=%v", calls.Load(), creates, err)
			}
		})
	}
}
