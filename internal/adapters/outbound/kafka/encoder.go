package kafka

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	kafkago "github.com/segmentio/kafka-go"
	"go.opentelemetry.io/otel/trace"

	"github.com/claudioed/partner-onboarding/internal/adapters/kafka/cloudevents"
	"github.com/claudioed/partner-onboarding/internal/application/outbox"
	"github.com/claudioed/partner-onboarding/internal/domain/partnerapplication"
	"github.com/claudioed/partner-onboarding/internal/domain/shared"
)

// Topic is this service's integration-event topic.
const Topic = "retailnetwork.partner-onboarding.events"

// schemaVersion is the dataschema version of every payload below.
const schemaVersion = 1

// Wire payloads (CloudEvents `data`, camelCase JSON) pinned by
// apis/asyncapi.yaml. Arrays are always present, instants are RFC 3339 UTC and
// no payload carries contact data.

type submittedData struct {
	ApplicationID string    `json:"applicationId"`
	PartnerID     string    `json:"partnerId"`
	Lanes         []string  `json:"lanes"`
	SubmittedAt   time.Time `json:"submittedAt"`
}

type reviewStartedData struct {
	ApplicationID string    `json:"applicationId"`
	PartnerID     string    `json:"partnerId"`
	StartedAt     time.Time `json:"startedAt"`
}

type approvedData struct {
	ApplicationID string   `json:"applicationId"`
	PartnerID     string   `json:"partnerId"`
	LegalName     string   `json:"legalName"`
	Lanes         []string `json:"lanes"`
	// AckWindowMinutes is present only with the VENDOR lane.
	AckWindowMinutes int       `json:"ackWindowMinutes,omitempty"`
	ApprovedAt       time.Time `json:"approvedAt"`
}

type rejectedData struct {
	ApplicationID string    `json:"applicationId"`
	PartnerID     string    `json:"partnerId"`
	Reason        string    `json:"reason"`
	RejectedAt    time.Time `json:"rejectedAt"`
}

type withdrawnData struct {
	ApplicationID string    `json:"applicationId"`
	PartnerID     string    `json:"partnerId"`
	WithdrawnAt   time.Time `json:"withdrawnAt"`
}

// Encoder implements outbox.Encoder: each domain event becomes one outbox
// message holding the CloudEvents bytes, the Kafka key (the subject) and the
// content-type header. The CloudEvents `id` is minted HERE, once, and persisted
// with the outbox row, so a relay retry republishes the same id.
type Encoder struct {
	// NewID mints a CloudEvents id; uuid.NewString when nil.
	NewID func() string
	// Topic overrides the destination topic (Topic when empty); tests use it
	// to isolate their topic on a shared broker.
	Topic string
}

// NewEncoder returns an Encoder minting random UUID v4 ids.
func NewEncoder() *Encoder { return &Encoder{NewID: uuid.NewString} }

var _ outbox.Encoder = (*Encoder)(nil)

// Encode encodes events in order. An event type it does not publish is a
// programming error and fails the whole call.
func (e *Encoder) Encode(events ...shared.Event) ([]outbox.Message, error) {
	newID := e.NewID
	if newID == nil {
		newID = uuid.NewString
	}
	out := make([]outbox.Message, 0, len(events))
	for _, ev := range events {
		data, err := payloadFor(ev)
		if err != nil {
			return nil, err
		}
		msg, err := buildMessage(ev, newID(), e.topic(), data)
		if err != nil {
			return nil, err
		}
		out = append(out, msg)
	}
	return out, nil
}

func (e *Encoder) topic() string {
	if e.Topic != "" {
		return e.Topic
	}
	return Topic
}

func buildMessage(ev shared.Event, id, topic string, data any) (outbox.Message, error) {
	value, err := cloudevents.New(cloudevents.Spec{
		ID: id, Entity: ev.Entity(), EventName: ev.EventName(), Subject: ev.SubjectID(), Time: ev.OccurredAt(),
		Stream: cloudevents.StreamEvents, Version: schemaVersion, Data: data,
	})
	if err != nil {
		return outbox.Message{}, fmt.Errorf("encode %s: %w", ev.EventName(), err)
	}
	ct := cloudevents.ContentTypeHeader()
	return outbox.Message{
		EventID: id, Topic: topic, EventType: cloudevents.Type(ev.Entity(), ev.EventName()), Subject: ev.SubjectID(),
		Key: []byte(ev.SubjectID()), DataSchema: cloudevents.DataSchema(cloudevents.StreamEvents, ev.EventName(), schemaVersion),
		Value: value, Headers: []outbox.Header{{Key: ct.Key, Value: string(ct.Value)}},
	}, nil
}

func payloadFor(ev shared.Event) (any, error) {
	switch e := ev.(type) {
	case partnerapplication.Submitted:
		return submittedData{ApplicationID: string(e.ApplicationID), PartnerID: string(e.PartnerID), Lanes: laneNames(e.Lanes), SubmittedAt: e.At}, nil
	case partnerapplication.ReviewStarted:
		return reviewStartedData{ApplicationID: string(e.ApplicationID), PartnerID: string(e.PartnerID), StartedAt: e.At}, nil
	case partnerapplication.Approved:
		return approvedData{
			ApplicationID: string(e.ApplicationID), PartnerID: string(e.PartnerID), LegalName: e.LegalName,
			Lanes: laneNames(e.Lanes), AckWindowMinutes: e.AckWindowMinutes, ApprovedAt: e.At,
		}, nil
	case partnerapplication.Rejected:
		return rejectedData{ApplicationID: string(e.ApplicationID), PartnerID: string(e.PartnerID), Reason: e.Reason, RejectedAt: e.At}, nil
	case partnerapplication.Withdrawn:
		return withdrawnData{ApplicationID: string(e.ApplicationID), PartnerID: string(e.PartnerID), WithdrawnAt: e.At}, nil
	}
	return nil, fmt.Errorf("kafka encoder: %T is not a published event", ev)
}

func laneNames(lanes []partnerapplication.Lane) []string {
	out := make([]string, len(lanes))
	for i, l := range lanes {
		out[i] = string(l)
	}
	return out
}

// Headers converts the stored outbox headers to Kafka headers.
func Headers(hs []outbox.Header) []kafkago.Header {
	out := make([]kafkago.Header, len(hs))
	for i, h := range hs {
		out[i] = kafkago.Header{Key: h.Key, Value: []byte(h.Value)}
	}
	return out
}

// Writer is the part of *kafkago.Writer the relay sink needs.
type Writer interface {
	WriteMessages(ctx context.Context, msgs ...kafkago.Message) error
}

// Sink writes outbox messages to Kafka; each message names its own topic, so
// the writer behind it has none (see NewWriter).
type Sink struct{ W Writer }

// Send writes msgs, in order, and returns when the broker acknowledged them.
func (s Sink) Send(ctx context.Context, msgs ...outbox.Message) error {
	out := make([]kafkago.Message, len(msgs))
	spans := make([]trace.Span, len(msgs))
	for i, m := range msgs {
		out[i] = kafkago.Message{Topic: m.Topic, Key: m.Key, Value: m.Value, Headers: Headers(m.Headers)}
		spans[i] = startPublishSpan(ctx, &out[i])
	}
	err := s.W.WriteMessages(ctx, out...)
	for _, span := range spans {
		endPublishSpan(span, err)
	}
	if err != nil {
		return fmt.Errorf("write %d messages to kafka: %w", len(out), err)
	}
	return nil
}
