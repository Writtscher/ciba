// Package actuator is the operational side of the service: its health state and the handler
// that serves it.
package actuator

import "context"

// Status is the overall state of the service.
type Status string

const (
	StatusUp   Status = "UP"
	StatusDown Status = "DOWN"
)

// Contributor is a part of the service whose health counts for the whole service, e.g. the
// NATS consumer.
type Contributor interface {
	IsHealthy() bool
}

// HealthService reports the service as up while all its contributors are healthy.
type HealthService struct {
	contributors []Contributor
}

func NewHealthService(contributors ...Contributor) *HealthService {
	return &HealthService{contributors: contributors}
}

func (s *HealthService) Check(_ context.Context) Status {
	for _, contributor := range s.contributors {
		if !contributor.IsHealthy() {
			return StatusDown
		}
	}
	return StatusUp
}
