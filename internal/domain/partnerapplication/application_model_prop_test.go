package partnerapplication_test

import (
	"errors"
	"testing"
	"time"

	"pgregory.net/rapid"

	"github.com/claudioed/partner-onboarding/internal/domain/partnerapplication"
	"github.com/claudioed/partner-onboarding/internal/domain/shared"
)

// lifecycle drives one application with random commands against a tiny model of
// the state machine of the context contract.
type lifecycle struct {
	app     *partnerapplication.Application
	status  partnerapplication.Status
	version int64
	now     time.Time
}

// next is the model: the statuses a command moves from, and its target.
var next = map[string]struct {
	from []partnerapplication.Status
	to   partnerapplication.Status
}{
	"review":   {[]partnerapplication.Status{partnerapplication.StatusSubmitted}, partnerapplication.StatusUnderReview},
	"approve":  {[]partnerapplication.Status{partnerapplication.StatusUnderReview}, partnerapplication.StatusApproved},
	"reject":   {[]partnerapplication.Status{partnerapplication.StatusUnderReview}, partnerapplication.StatusRejected},
	"withdraw": {[]partnerapplication.Status{partnerapplication.StatusSubmitted, partnerapplication.StatusUnderReview}, partnerapplication.StatusWithdrawn},
}

func (l *lifecycle) step(t *rapid.T, name string, run func(time.Time) ([]shared.Event, error)) {
	l.now = l.now.Add(time.Second)
	events, err := run(l.now)
	rule := next[name]
	switch {
	case contains(rule.from, l.status):
		l.status, l.version = rule.to, l.version+1
		if err != nil || len(events) != 1 {
			t.Fatalf("%s: events %v err %v", name, events, err)
		}
	case l.status == rule.to:
		if err != nil || len(events) != 0 {
			t.Fatalf("%s repeated: events %v err %v", name, events, err)
		}
	default:
		if !errors.Is(err, shared.ErrIllegalTransition) || len(events) != 0 {
			t.Fatalf("%s from %s: events %v err %v", name, l.status, events, err)
		}
	}
}

func (l *lifecycle) review(t *rapid.T) {
	l.step(t, "review", l.app.StartReview)
}
func (l *lifecycle) approve(t *rapid.T)  { l.step(t, "approve", l.app.Approve) }
func (l *lifecycle) withdraw(t *rapid.T) { l.step(t, "withdraw", l.app.Withdraw) }
func (l *lifecycle) reject(t *rapid.T) {
	reason := rapid.StringMatching(`[a-z]{1,200}`).Draw(t, "reason")
	l.step(t, "reject", func(at time.Time) ([]shared.Event, error) { return l.app.Reject(reason, at) })
}

func (l *lifecycle) check(t *rapid.T) {
	s := l.app.Snapshot()
	if s.Status != l.status || s.Version != l.version {
		t.Fatalf("aggregate %s v%d, model %s v%d", s.Status, s.Version, l.status, l.version)
	}
	if _, err := partnerapplication.Restore(s); err != nil {
		t.Fatalf("a reachable state does not restore: %v", err)
	}
}

func TestLifecycleProp(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		l := &lifecycle{app: submitted(t), status: partnerapplication.StatusSubmitted, version: 1, now: t0}
		rt.Repeat(map[string]func(*rapid.T){
			"review": l.review, "approve": l.approve, "reject": l.reject, "withdraw": l.withdraw, "": l.check,
		})
	})
}
