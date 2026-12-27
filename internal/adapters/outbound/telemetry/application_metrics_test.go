package telemetry

import (
	"context"
	"testing"

	"go.opentelemetry.io/otel"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"

	"github.com/claudioed/partner-onboarding/internal/domain/partnerapplication"
)

func TestApplicationMetricsCountsByStatus(t *testing.T) {
	reader := sdkmetric.NewManualReader()
	previous := otel.GetMeterProvider()
	otel.SetMeterProvider(sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader)))
	t.Cleanup(func() { otel.SetMeterProvider(previous) })

	m, err := NewApplicationMetrics()
	if err != nil {
		t.Fatal(err)
	}
	m.StatusReached(context.Background(), partnerapplication.StatusApproved)
	m.StatusReached(context.Background(), partnerapplication.StatusApproved)

	var rm metricdata.ResourceMetrics
	if err := reader.Collect(context.Background(), &rm); err != nil {
		t.Fatal(err)
	}
	for _, sm := range rm.ScopeMetrics {
		for _, got := range sm.Metrics {
			if got.Name != "partner_onboarding.application.transitions" {
				continue
			}
			sum, ok := got.Data.(metricdata.Sum[int64])
			if !ok || len(sum.DataPoints) != 1 || sum.DataPoints[0].Value != 2 {
				t.Fatalf("data = %+v", got.Data)
			}
			if v, _ := sum.DataPoints[0].Attributes.Value("status"); v.AsString() != "APPROVED" {
				t.Fatalf("status = %q", v.AsString())
			}
			return
		}
	}
	t.Fatal("the counter was not exported")
}
