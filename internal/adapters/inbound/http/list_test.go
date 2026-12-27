package http_test

import (
	"encoding/base64"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"
)

func list(t *testing.T, a *api, query string) ([]string, string, string) {
	t.Helper()
	r := a.do(http.MethodGet, "/applications"+query, "", "")
	if r.status != http.StatusOK {
		t.Fatalf("list %s = %d %s", query, r.status, r.body)
	}
	m := r.json(t)
	items := m["items"].([]any)
	ids := make([]string, len(items))
	for i, it := range items {
		ids[i] = it.(map[string]any)["applicationId"].(string)
	}
	next, _ := m["nextCursor"].(string)
	return ids, next, r.body
}

func TestListPagesWithoutContactData(t *testing.T) {
	a := newAPI()
	if _, next, body := list(t, a, ""); next != "" || strings.TrimSpace(body) != `{"items":[]}` {
		t.Fatalf("empty list = %s", body)
	}
	for _, p := range []string{"c", "a", "b"} {
		a.submit(t, p)
		a.clock.Advance(time.Minute)
	}
	ids, next, raw := list(t, a, "?limit=2")
	if !slices.Equal(ids, []string{"app-1", "app-2"}) || next == "" {
		t.Fatalf("page 1 = %v %q", ids, next)
	}
	if strings.Contains(raw, "contact") || strings.Contains(raw, "example.test") {
		t.Fatalf("a list row carries contact data: %s", raw)
	}
	ids, next, _ = list(t, a, "?limit=2&cursor="+next)
	if !slices.Equal(ids, []string{"app-3"}) || next != "" {
		t.Fatalf("page 2 = %v %q", ids, next)
	}
	if r := a.post("/applications/app-2/reviews", ""); r.status != 200 {
		t.Fatal(r.body)
	}
	if ids, _, _ = list(t, a, "?status=UNDER_REVIEW"); !slices.Equal(ids, []string{"app-2"}) {
		t.Fatalf("under review = %v", ids)
	}
}

func TestListRefusals(t *testing.T) {
	a := newAPI()
	notATime := base64.RawURLEncoding.EncodeToString([]byte(`{"s":"yesterday","i":"app-1"}`))
	for query, slug := range map[string]string{
		"?limit=0": "invalid-limit", "?limit=501": "invalid-limit", "?limit=": "invalid-limit",
		"?cursor=!!": "invalid-cursor", "?cursor=" + notATime: "invalid-cursor",
		"?offset=1": "unknown-query-parameter", "?status=OPEN": "malformed-request",
		"?status=": "malformed-request", "?status=SUBMITTED&status=APPROVED": "malformed-request",
	} {
		r := a.do(http.MethodGet, "/applications"+query, "", "")
		if r.status != 400 || r.json(t)["type"] != "/problems/"+slug {
			t.Errorf("%s = %d %s, want %s", query, r.status, r.body, slug)
		}
	}
}
