package actuator

import (
	"context"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

// RegisterUpMetrics registers the gauge ciba_event_service_up with one series per component,
// labeled with its name: 1 while the component is healthy, otherwise 0. The health is checked
// on every scrape. It panics if the gauge is already registered.
func RegisterUpMetrics(registerer prometheus.Registerer, components map[string]Contributor) {
	factory := promauto.With(registerer)
	for name, component := range components {
		factory.NewGaugeFunc(
			prometheus.GaugeOpts{
				Name:        "ciba_event_service_up",
				Help:        "Whether a component the service depends on is healthy (1) or not (0).",
				ConstLabels: prometheus.Labels{"component": name},
			},
			func() float64 {
				// A scrape passes no context; the contributors bound their own checks in time.
				if component.IsHealthy(context.Background()) {
					return 1
				}
				return 0
			},
		)
	}
}
