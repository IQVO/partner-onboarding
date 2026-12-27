//go:build integration

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	outboundkafka "github.com/claudioed/partner-onboarding/internal/adapters/outbound/kafka"
	"github.com/claudioed/partner-onboarding/internal/testing/kafkatest"
	"github.com/claudioed/partner-onboarding/internal/testing/pgtest"
)

// The end-to-end proof that the shipped binary is really wired: the test boots
// the REAL entry point (run, in-process) against testcontainers Postgres and
// Kafka with nothing but the environment a deployment sets, and drives it only
// through REST and Kafka. Every Kafka read is bounded by a deadline.

func TestMain(m *testing.M) {
	code := m.Run()
	pgtest.Shutdown()
	kafkatest.Shutdown()
	os.Exit(code)
}

func freeAddr(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = l.Close() }()
	return l.Addr().String()
}

type service struct {
	base string
	stop func() error
}

func boot(t *testing.T, env map[string]string) *service {
	t.Helper()
	addr := freeAddr(t)
	for k, v := range env {
		t.Setenv(k, v)
	}
	t.Setenv("HTTP_ADDR", addr)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- run(ctx) }()
	var (
		once    sync.Once
		stopErr error
	)
	s := &service{base: "http://" + addr, stop: func() error {
		once.Do(func() {
			cancel()
			select {
			case stopErr = <-done:
			case <-time.After(60 * time.Second):
				stopErr = fmt.Errorf("the service did not stop")
			}
		})
		return stopErr
	}}
	t.Cleanup(func() { _ = s.stop() })
	eventually(t, 90*time.Second, "readyz to report ready", func() bool {
		resp, err := http.Get(s.base + "/readyz")
		if err != nil {
			return false
		}
		defer func() { _ = resp.Body.Close() }()
		return resp.StatusCode == 200
	})
	return s
}

func eventually(t *testing.T, within time.Duration, what string, cond func() bool, last ...func() string) {
	t.Helper()
	for deadline := time.Now().Add(within); time.Now().Before(deadline); time.Sleep(100 * time.Millisecond) {
		if cond() {
			return
		}
	}
	detail := ""
	if len(last) > 0 {
		detail = ": last reply " + last[0]()
	}
	t.Fatalf("timed out waiting for %s%s", what, detail)
}

type reply struct {
	status int
	body   string
}

func (s *service) call(t *testing.T, method, path, key, body string) reply {
	t.Helper()
	req, err := http.NewRequest(method, s.base+path, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if key != "" {
		req.Header.Set("Idempotency-Key", key)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	b, _ := io.ReadAll(resp.Body)
	return reply{status: resp.StatusCode, body: string(b)}
}

func (r reply) field(t *testing.T, name string) any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(r.body), &m); err != nil {
		t.Fatalf("not JSON: %s", r.body)
	}
	return m[name]
}

const submission = `{"partnerId":"heron","legalName":"Blue Heron Supplies","contactName":"Ada Example",
 "contactEmail":"ada@example.test","countryCode":"NL","lanes":["SELLER","VENDOR"],"ackWindowMinutes":240,"agreementVersion":"2026-01"}`

// A submission, reviewed and approved over real REST, reaches the real topic as
// CloudEvents keyed by the application, with no contact data.
func TestRealWiringPublishesTheLifecycle(t *testing.T) {
	kafkatest.CreateTopic(t, outboundkafka.Topic)
	s := boot(t, map[string]string{
		"DATABASE_URL": pgtest.URL(t), "KAFKA_BROKERS": strings.Join(kafkatest.Brokers(t), ","),
		"OUTBOX_RELAY_INTERVAL": "100ms", "SHUTDOWN_DRAIN_DELAY": "0",
	})
	created := s.call(t, "POST", "/applications", "k-submit", submission)
	if created.status != 201 {
		t.Fatalf("submit: %d %s", created.status, created.body)
	}
	id, _ := created.field(t, "applicationId").(string)
	if r := s.call(t, "POST", "/applications/"+id+"/reviews", "k-review", ""); r.status != 200 {
		t.Fatalf("review: %d %s", r.status, r.body)
	}
	if r := s.call(t, "POST", "/applications/"+id+"/approvals", "k-approve", ""); r.status != 200 || r.field(t, "status") != "APPROVED" {
		t.Fatalf("approve: %d %s", r.status, r.body)
	}
	msgs := kafkatest.ReadKeyed(t, outboundkafka.Topic, id, 3, 60*time.Second)
	for i, name := range []string{"PartnerApplicationSubmitted", "PartnerApplicationReviewStarted", "PartnerApplicationApproved"} {
		value := string(msgs[i].Value)
		if !strings.Contains(value, "com.retailnetwork.partner.partner-onboarding.partnerapplication."+name) || strings.Contains(value, "example.test") {
			t.Errorf("message %d = %s", i, value)
		}
	}
	if err := s.stop(); err != nil {
		t.Fatalf("shutdown: %v", err)
	}
}
