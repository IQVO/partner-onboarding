package shared_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/claudioed/partner-onboarding/internal/domain/shared"
)

func TestValidText(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want bool
	}{
		{"plain", "Blue Heron Supplies", true},
		{"non ascii", "Été Ω", true},
		{"at the limit", strings.Repeat("é", 10), true},
		{"over the limit", strings.Repeat("a", 11), false},
		{"empty", "", false},
		{"blank", "   ", false},
		{"leading space", " a", false},
		{"trailing space", "a ", false},
		{"control", "a\nb", false},
		{"delete", "a\x7fb", false},
		{"nul", "a\x00b", false},
		{"invalid utf-8", "a\xffb", false},
	}
	for _, c := range cases {
		limit := 10
		if c.name == "plain" {
			limit = 40
		}
		if got := shared.ValidText(c.in, limit); got != c.want {
			t.Errorf("%s: ValidText(%q, %d) = %v, want %v", c.name, c.in, limit, got, c.want)
		}
	}
}

func TestErrorsWrapTheirSentinel(t *testing.T) {
	err := shared.Invalid("field %s", "x")
	if !errors.Is(err, shared.ErrValidation) || err.Error() != "validation failed: field x" {
		t.Errorf("Invalid = %v", err)
	}
	err = shared.Corrupt("row %d", 1)
	if !errors.Is(err, shared.ErrInvalidSnapshot) || err.Error() != "invalid snapshot: row 1" {
		t.Errorf("Corrupt = %v", err)
	}
}

func TestUTCTruncatesToMicrosecondsAndKeepsZero(t *testing.T) {
	if !shared.UTC(time.Time{}).IsZero() {
		t.Error("zero time must stay zero")
	}
	zone := time.FixedZone("x", 3600)
	in := time.Date(2026, 1, 2, 3, 4, 5, 123456789, zone)
	got := shared.UTC(in)
	want := time.Date(2026, 1, 2, 2, 4, 5, 123456000, time.UTC)
	if !got.Equal(want) || got.Location() != time.UTC {
		t.Errorf("UTC = %v, want %v", got, want)
	}
}

func TestHeader(t *testing.T) {
	at := time.Unix(10, 0).UTC()
	h := shared.Header{Version: 3, At: at}
	if h.AggregateVersion() != 3 || !h.OccurredAt().Equal(at) {
		t.Errorf("Header = %+v", h)
	}
}
