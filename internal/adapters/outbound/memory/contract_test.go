package memory_test

import (
	"testing"
	"time"

	"github.com/claudioed/partner-onboarding/internal/adapters/outbound/memory"
	"github.com/claudioed/partner-onboarding/internal/adapters/outbound/repocontract"
)

var t0 = time.Date(2026, 10, 23, 10, 0, 0, 0, time.UTC)

func TestMemoryDoublesHonourTheRepositoryContract(t *testing.T) {
	repocontract.Run(t, func(*testing.T) repocontract.Env {
		clock := memory.NewClock(t0)
		s := memory.NewStore(clock)
		return repocontract.Env{
			Applications: s.Applications(), Outbox: s.Outbox(), UoW: s.UnitOfWork(), Idempotency: s.Idempotency(),
			Clock: clock, OutboxCount: func(*testing.T) int { return len(s.Events()) },
		}
	})
}
