//go:build integration

package kafka_test

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/claudioed/partner-onboarding/internal/adapters/outbound/kafka"
	"github.com/claudioed/partner-onboarding/internal/testing/kafkatest"
)

func TestMain(m *testing.M) {
	code := m.Run()
	kafkatest.Shutdown()
	os.Exit(code)
}

// The sink over the production writer publishes the encoded bytes, key and
// content-type header to a real broker, one row per call without waiting for
// the batch timeout.
func TestSinkPublishesToARealBroker(t *testing.T) {
	const topic = "partner-onboarding.sink-test"
	kafkatest.CreateTopic(t, topic)
	msgs, err := (&kafka.Encoder{Topic: topic}).Encode(events()["PartnerApplicationWithdrawn"])
	if err != nil {
		t.Fatal(err)
	}
	w := kafka.NewWriter(strings.Join(kafkatest.Brokers(t), ","))
	t.Cleanup(func() { _ = w.Close() })
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := (kafka.Sink{W: w}).Send(ctx, msgs...); err != nil {
		t.Fatal(err)
	}
	got := kafkatest.ReadKeyed(t, topic, "app-1", 1, 30*time.Second)
	if string(got[0].Value) != string(msgs[0].Value) {
		t.Errorf("value = %s", got[0].Value)
	}
}
