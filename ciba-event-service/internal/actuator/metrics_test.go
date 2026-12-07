package actuator

import (
	"context"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
)

func TestRegisterUpMetricsReportsEachComponent(t *testing.T) {
	t.Parallel()
	// given
	registry := prometheus.NewRegistry()
	RegisterUpMetrics(
		registry,
		map[string]Contributor{
			"nats":     stubContributor(true),
			"database": stubContributor(false),
		},
	)

	// when
	families, err := registry.Gather()

	// then
	if err != nil {
		t.Fatalf("Gather() error = %v", err)
	}
	if len(families) != 1 {
		t.Fatalf("gathered %d metric families, want 1", len(families))
	}
	if got := families[0].GetName(); got != "ciba_event_service_up" {
		t.Errorf("name = %q, want ciba_event_service_up", got)
	}
	want := map[string]float64{"nats": 1, "database": 0}
	got := map[string]float64{}
	for _, metric := range families[0].GetMetric() {
		for _, label := range metric.GetLabel() {
			if label.GetName() == "component" {
				got[label.GetValue()] = metric.GetGauge().GetValue()
			}
		}
	}
	for component, wantValue := range want {
		if got[component] != wantValue {
			t.Errorf("up{component=%q} = %v, want %v", component, got[component], wantValue)
		}
	}
	if len(got) != len(want) {
		t.Errorf("components = %v, want %v", got, want)
	}
}

func TestRegisterUpMetricsChecksOnEveryScrape(t *testing.T) {
	t.Parallel()
	// given
	registry := prometheus.NewRegistry()
	contributor := &toggleContributor{}
	RegisterUpMetrics(
		registry,
		map[string]Contributor{"nats": contributor},
	)
	contributor.healthy = true

	// when
	families, err := registry.Gather()

	// then
	if err != nil {
		t.Fatalf("Gather() error = %v", err)
	}
	if got := families[0].GetMetric()[0].GetGauge().GetValue(); got != 1 {
		t.Errorf("up = %v, want 1 after the contributor became healthy", got)
	}
}

type toggleContributor struct {
	healthy bool
}

func (c *toggleContributor) IsHealthy(context.Context) bool {
	return c.healthy
}
