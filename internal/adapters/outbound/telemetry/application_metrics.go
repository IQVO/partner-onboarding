package telemetry

import (
	"context"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"

	"github.com/claudioed/partner-onboarding/internal/application/ports"
	"github.com/claudioed/partner-onboarding/internal/domain/partnerapplication"
)

// meterName scopes this service's own instruments.
const meterName = "github.com/claudioed/partner-onboarding"

// transitionsName is the business metric of the context: the applications that
// reached each state.
const transitionsName = "partner_onboarding.application.transitions"

// statusKey is the state reached; five fixed values.
const statusKey = attribute.Key("status")

// ApplicationMetrics implements ports.ApplicationMetrics against the global
// MeterProvider.
type ApplicationMetrics struct {
	counter metric.Int64Counter
}

var _ ports.ApplicationMetrics = (*ApplicationMetrics)(nil)

// NewApplicationMetrics registers the counter. Call it after Setup so the
// instrument binds to the real MeterProvider.
func NewApplicationMetrics() (*ApplicationMetrics, error) {
	counter, err := otel.Meter(meterName).Int64Counter(
		transitionsName,
		metric.WithDescription("Applications that reached a state (status). Many SUBMITTED with few decisions means "+
			"reviews are queuing."),
		metric.WithUnit("{application}"),
	)
	if err != nil {
		return nil, err
	}
	return &ApplicationMetrics{counter: counter}, nil
}

// StatusReached implements ports.ApplicationMetrics.
func (m *ApplicationMetrics) StatusReached(ctx context.Context, status partnerapplication.Status) {
	m.counter.Add(ctx, 1, metric.WithAttributes(statusKey.String(string(status))))
}
