package kafka_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/claudioed/partner-onboarding/internal/adapters/kafka/cloudevents"
	"github.com/claudioed/partner-onboarding/internal/adapters/outbound/kafka"
	"github.com/claudioed/partner-onboarding/internal/domain/partnerapplication"
	"github.com/claudioed/partner-onboarding/internal/domain/shared"
)

var at = time.Date(2026, 3, 1, 10, 0, 0, 123456000, time.UTC)

const eventID = "6f1c2b7e-4c3a-4a1d-9f0b-6c2b8a7d1e33"

func events() map[string]shared.Event {
	header := shared.Header{Version: 3, At: at}
	lanes := []partnerapplication.Lane{partnerapplication.LaneSeller, partnerapplication.LaneVendor}
	return map[string]shared.Event{
		"PartnerApplicationSubmitted":     partnerapplication.Submitted{Header: header, ApplicationID: "app-1", PartnerID: "heron", Lanes: lanes},
		"PartnerApplicationReviewStarted": partnerapplication.ReviewStarted{Header: header, ApplicationID: "app-1", PartnerID: "heron"},
		"PartnerApplicationApproved": partnerapplication.Approved{
			Header: header, ApplicationID: "app-1", PartnerID: "heron", LegalName: "Blue Heron Supplies", Lanes: lanes, AckWindowMinutes: 240,
		},
		"PartnerApplicationRejected":  partnerapplication.Rejected{Header: header, ApplicationID: "app-1", PartnerID: "heron", Reason: "incomplete papers"},
		"PartnerApplicationWithdrawn": partnerapplication.Withdrawn{Header: header, ApplicationID: "app-1", PartnerID: "heron"},
	}
}

// golden compares value with testdata/<name>.golden.json.
func golden(t *testing.T, name string, value []byte) {
	t.Helper()
	want, err := os.ReadFile(filepath.Join("testdata", name+".golden.json"))
	if err != nil {
		t.Fatalf("read golden (%v); encoded was:\n%s", err, value)
	}
	if strings.TrimSpace(string(want)) != string(value) {
		t.Errorf("%s:\n got %s\nwant %s", name, value, strings.TrimSpace(string(want)))
	}
}

// The wire bytes of each of the five published types, exactly.
func TestEveryEventEncodesToItsGoldenCloudEvent(t *testing.T) {
	enc := &kafka.Encoder{NewID: func() string { return eventID }}
	for name, ev := range events() {
		msgs, err := enc.Encode(ev)
		if err != nil || len(msgs) != 1 {
			t.Fatalf("%s: %v %v", name, msgs, err)
		}
		m := msgs[0]
		golden(t, name, m.Value)
		if m.Topic != "retailnetwork.partner-onboarding.events" || string(m.Key) != "app-1" || m.Subject != "app-1" || m.EventID != eventID {
			t.Errorf("%s: message = %+v", name, m)
		}
		if m.EventType != "com.retailnetwork.partner.partner-onboarding.partnerapplication."+name ||
			m.DataSchema != "urn:retailnetwork:partner-onboarding:events:"+name+":v1" {
			t.Errorf("%s: type %s schema %s", name, m.EventType, m.DataSchema)
		}
		if len(m.Headers) != 1 || m.Headers[0].Key != "content-type" || m.Headers[0].Value != cloudevents.MediaType {
			t.Errorf("%s: headers %v", name, m.Headers)
		}
		if _, err := cloudevents.Decode(m.Value); err != nil {
			t.Errorf("%s: not a CloudEvent: %v", name, err)
		}
	}
}

// ackWindowMinutes is on the wire only with the VENDOR lane, and no event
// carries contact data.
func TestApprovedOmitsTheAckWindowWithoutTheVendorLane(t *testing.T) {
	msgs, err := kafka.NewEncoder().Encode(partnerapplication.Approved{
		Header: shared.Header{Version: 3, At: at}, ApplicationID: "app-2", PartnerID: "teal", LegalName: "Teal Goods",
		Lanes: []partnerapplication.Lane{partnerapplication.LaneSeller},
	})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(msgs[0].Value), "ackWindowMinutes") || msgs[0].EventID == "" {
		t.Errorf("value = %s", msgs[0].Value)
	}
	for _, ev := range events() {
		out, err := kafka.NewEncoder().Encode(ev)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(out[0].Value), "contact") {
			t.Errorf("contact data on the wire: %s", out[0].Value)
		}
	}
}

type unknownEvent struct{ shared.Header }

func (unknownEvent) EventName() string { return "Unknown" }
func (unknownEvent) Entity() string    { return "x" }
func (unknownEvent) SubjectID() string { return "x" }

func TestEncodeRefusesAnUnpublishedEvent(t *testing.T) {
	if _, err := kafka.NewEncoder().Encode(unknownEvent{}); err == nil {
		t.Fatal("want an error")
	}
}

func TestEncodeHonoursATopicOverrideAndAZeroEncoder(t *testing.T) {
	ev := events()["PartnerApplicationWithdrawn"]
	msgs, err := (&kafka.Encoder{Topic: "other"}).Encode(ev)
	if err != nil || msgs[0].Topic != "other" || msgs[0].EventID == "" {
		t.Fatalf("msgs = %+v, %v", msgs, err)
	}
}
