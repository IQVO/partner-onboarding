package http_test

import (
	"net/http"
	"slices"
	"strings"
	"testing"
)

func TestSubmitAndGet(t *testing.T) {
	a := newAPI()
	r := a.post("/applications", body("heron"))
	want := `{"applicationId":"app-1","partnerId":"heron","legalName":"Blue Heron Supplies","countryCode":"NL",` +
		`"lanes":["SELLER","VENDOR"],"ackWindowMinutes":240,"agreementVersion":"2026-01","status":"SUBMITTED",` +
		`"submittedAt":"2026-03-01T10:00:00Z","version":1,"contactName":"Ada Example","contactEmail":"ada@example.test"}`
	if r.status != http.StatusCreated || strings.TrimSpace(r.body) != want {
		t.Fatalf("submit = %d\n got %s\nwant %s", r.status, r.body, want)
	}
	got := a.do(http.MethodGet, "/applications/app-1", "", "")
	if got.status != http.StatusOK || strings.TrimSpace(got.body) != want {
		t.Fatalf("get = %d %s", got.status, got.body)
	}
}

func TestLifecycleRoutes(t *testing.T) {
	a := newAPI()
	id := a.submit(t, "heron")
	step := func(path, payload, status string) map[string]any {
		t.Helper()
		r := a.post("/applications/"+id+path, payload)
		if r.status != http.StatusOK {
			t.Fatalf("%s = %d %s", path, r.status, r.body)
		}
		m := r.json(t)
		if m["status"] != status {
			t.Fatalf("%s: status %v", path, m["status"])
		}
		return m
	}
	step("/reviews", "", "UNDER_REVIEW")
	m := step("/rejections", `{"reason":"incomplete papers"}`, "REJECTED")
	if m["decisionReason"] != "incomplete papers" || m["decidedAt"] == nil {
		t.Fatalf("rejected = %v", m)
	}
	id = a.submit(t, "heron")
	step("/reviews", "", "UNDER_REVIEW")
	step("/approvals", "", "APPROVED")
	step("/approvals", "", "APPROVED") // already in effect: 200, no event
	id = a.submit(t, "teal")
	step("/withdrawals", "", "WITHDRAWN")
	var names []string
	for _, e := range a.store.Events() {
		names = append(names, strings.TrimPrefix(e.EventName(), "PartnerApplication"))
	}
	want := []string{"Submitted", "ReviewStarted", "Rejected", "Submitted", "ReviewStarted", "Approved", "Submitted", "Withdrawn"}
	if !slices.Equal(names, want) {
		t.Fatalf("events = %v", names)
	}
}

func TestSellerOnlyOmitsTheAckWindow(t *testing.T) {
	a := newAPI()
	r := a.post("/applications", `{"partnerId":"teal","legalName":"Teal Goods","contactName":"Bo","contactEmail":"bo@example.test",`+
		`"countryCode":"DE","lanes":["SELLER"],"agreementVersion":"1"}`)
	if r.status != http.StatusCreated || strings.Contains(r.body, "ackWindowMinutes") || strings.Contains(r.body, "decidedAt") {
		t.Fatalf("reply = %d %s", r.status, r.body)
	}
}

func TestDomainRefusals(t *testing.T) {
	a := newAPI()
	id := a.submit(t, "heron")
	wantProblem(t, a.post("/applications", body("heron")), 409, "partner-id-taken")
	wantProblem(t, a.post("/applications", body("bad id")), 422, "validation-failed")
	wantProblem(t, a.post("/applications", `{}`), 422, "validation-failed")
	wantProblem(t, a.post("/applications/"+id+"/approvals", ""), 409, "illegal-transition")
	wantProblem(t, a.post("/applications/"+id+"/rejections", `{"reason":""}`), 422, "validation-failed")
	wantProblem(t, a.post("/applications/app-404/reviews", ""), 404, "not-found")
	wantProblem(t, a.do(http.MethodGet, "/applications/app-404", "", ""), 404, "not-found")
	wantProblem(t, a.do(http.MethodGet, "/applications/"+strings.Repeat("a", 129), "", ""), 404, "not-found")
	wantProblem(t, a.post("/applications/"+strings.Repeat("a", 129)+"/reviews", ""), 404, "not-found")
}

func TestStrictDecoding(t *testing.T) {
	a := newAPI()
	id := a.submit(t, "heron")
	for name, payload := range map[string]string{
		"empty": "", "not json": "{", "unknown field": `{"partnerId":"x","surprise":1}`, "wrong type": `{"partnerId":1}`,
		"trailing data": body("x") + "{}", "string window": `{"ackWindowMinutes":"240"}`,
	} {
		if r := a.post("/applications", payload); r.status != 400 || r.json(t)["type"] != "/problems/malformed-request" {
			t.Errorf("%s = %d %s", name, r.status, r.body)
		}
	}
	wantProblem(t, a.post("/applications/"+id+"/rejections", `{"why":"x"}`), 400, "malformed-request")
	wantProblem(t, a.post("/applications", `{"legalName":"a\u0000b"}`), 400, "malformed-request")
	wantProblem(t, a.do(http.MethodGet, "/applications?status=%00", "", ""), 400, "malformed-request")
}

func TestEveryPostNeedsAnIdempotencyKey(t *testing.T) {
	a := newAPI()
	for _, path := range []string{
		"/applications", "/applications/app-1/reviews", "/applications/app-1/approvals",
		"/applications/app-1/rejections", "/applications/app-1/withdrawals",
	} {
		wantProblem(t, a.do(http.MethodPost, path, "", `{}`), 400, "idempotency-key-required")
	}
}

func TestIdempotentReplayAndReuse(t *testing.T) {
	a := newAPI()
	first := a.do(http.MethodPost, "/applications", "k-1", body("heron"))
	again := a.do(http.MethodPost, "/applications", "k-1", body("heron"))
	if first.status != 201 || again.status != 201 || again.body != first.body ||
		first.header.Get("Idempotency-Replayed") != "" || again.header.Get("Idempotency-Replayed") != "true" {
		t.Fatalf("first %d %s, again %d %s %v", first.status, first.body, again.status, again.body, again.header)
	}
	if len(a.store.Events()) != 1 {
		t.Fatalf("a replay raised events: %d", len(a.store.Events()))
	}
	wantProblem(t, a.do(http.MethodPost, "/applications", "k-1", body("teal")), 409, "idempotency-key-reused")
}

func TestARetryableRefusalReleasesTheKey(t *testing.T) {
	a := newAPI()
	id := a.submit(t, "heron")
	wantProblem(t, a.do(http.MethodPost, "/applications", "k-taken", body("heron")), 409, "partner-id-taken")
	if r := a.post("/applications/"+id+"/withdrawals", ""); r.status != 200 {
		t.Fatalf("withdraw = %d %s", r.status, r.body)
	}
	if r := a.do(http.MethodPost, "/applications", "k-taken", body("heron")); r.status != 201 {
		t.Fatalf("the retry under the released key = %d %s", r.status, r.body)
	}
}

func TestHealthAndReadiness(t *testing.T) {
	a := newAPI()
	for path, want := range map[string]string{"/healthz": `{"status":"ok"}`, "/readyz": `{"status":"ready"}`} {
		if r := a.do(http.MethodGet, path, "", ""); r.status != 200 || strings.TrimSpace(r.body) != want {
			t.Errorf("%s = %d %s", path, r.status, r.body)
		}
	}
}
