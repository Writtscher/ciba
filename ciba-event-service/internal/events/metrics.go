package events

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

// The results of a consumed event, the values of the label result.
const (
	resultStored      = "stored"
	resultRedelivered = "redelivered"
	resultDropped     = "dropped"
)

// consumerMetrics counts what happened to the consumed events and how long storing them took.
type consumerMetrics struct {
	consumed      *prometheus.CounterVec
	storeDuration prometheus.Histogram
}

func newConsumerMetrics(registerer prometheus.Registerer) *consumerMetrics {
	factory := promauto.With(registerer)
	metrics := &consumerMetrics{
		consumed: factory.NewCounterVec(
			prometheus.CounterOpts{
				Name: "ciba_event_service_events_consumed_total",
				Help: "User events read from NATS by result: stored, redelivered or dropped.",
			},
			[]string{"result"},
		),
		storeDuration: factory.NewHistogram(prometheus.HistogramOpts{
			Name:    "ciba_event_service_event_store_duration_seconds",
			Help:    "Duration of storing a user event in the database.",
			Buckets: prometheus.DefBuckets,
		}),
	}
	// Created up front, so a result that has not happened yet shows 0 instead of no series.
	for _, result := range []string{resultStored, resultRedelivered, resultDropped} {
		metrics.consumed.WithLabelValues(result)
	}
	return metrics
}
