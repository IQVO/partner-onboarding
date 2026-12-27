package partnerapplication

import (
	"slices"

	"github.com/claudioed/partner-onboarding/internal/domain/shared"
)

// Restore rebuilds a persisted application, validating every invariant.
func Restore(s Snapshot) (*Application, error) {
	s.Lanes = slices.Clone(s.Lanes)
	s.SubmittedAt, s.DecidedAt = shared.UTC(s.SubmittedAt), shared.UTC(s.DecidedAt)
	if err := check(s); err != nil {
		return nil, shared.Corrupt("application %q: %v", s.ID, err)
	}
	return &Application{s: s, loaded: s.Version}, nil
}
