// Package shared holds what the domain of partner-onboarding raises or
// implements: the domain errors, the Event interface and the value checks. It
// imports nothing outside the standard library.
//
// A missing aggregate is a repository miss (ports.ErrNotFound) and a version
// mismatch is ports.ErrConcurrentUpdate: neither is raised by the domain.
package shared

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

var (
	// ErrValidation marks a value that breaks a value-object rule (problem
	// type validation-failed, 422).
	ErrValidation = errors.New("validation failed")
	// ErrIllegalTransition marks a command that the aggregate's current state
	// does not allow (problem type illegal-transition, 409).
	ErrIllegalTransition = errors.New("illegal transition")
	// ErrInvalidSnapshot marks a persisted row that breaks an invariant. It is
	// an internal error, never a client error.
	ErrInvalidSnapshot = errors.New("invalid snapshot")
)

// Event is implemented by every domain event.
type Event interface {
	// EventName is the PascalCase event name.
	EventName() string
	// Entity is the lowercase, separator-free aggregate segment of the
	// CloudEvents type.
	Entity() string
	// SubjectID is the aggregate root id: the CloudEvents subject and the
	// Kafka key.
	SubjectID() string
	// AggregateVersion is the aggregate version AFTER the change.
	AggregateVersion() int64
	// OccurredAt is the instant of the change, from the caller's clock, in UTC.
	OccurredAt() time.Time
}

// Header is embedded in every event for the version and the instant.
type Header struct {
	Version int64
	At      time.Time
}

// AggregateVersion returns the aggregate version after the change.
func (h Header) AggregateVersion() int64 { return h.Version }

// OccurredAt returns when the change happened.
func (h Header) OccurredAt() time.Time { return h.At }

// Invalid returns an error wrapping ErrValidation with a formatted cause. A
// cause names the field and the rule, never the value: contact data must not
// reach an error text, which may be logged.
func Invalid(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrValidation, fmt.Sprintf(format, args...))
}

// Corrupt returns an error wrapping ErrInvalidSnapshot with a formatted cause.
func Corrupt(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrInvalidSnapshot, fmt.Sprintf(format, args...))
}

// ValidText reports whether s is valid UTF-8, trimmed, non-blank, at most
// limit characters and free of control characters.
func ValidText(s string, limit int) bool {
	if s == "" || !utf8.ValidString(s) || s != strings.TrimSpace(s) || utf8.RuneCountInString(s) > limit {
		return false
	}
	for _, r := range s {
		if r < 0x20 || r == 0x7f {
			return false
		}
	}
	return true
}

// UTC returns t in UTC truncated to the microsecond Postgres stores, keeping
// the zero time zero.
func UTC(t time.Time) time.Time {
	if t.IsZero() {
		return time.Time{}
	}
	return t.UTC().Truncate(time.Microsecond)
}
