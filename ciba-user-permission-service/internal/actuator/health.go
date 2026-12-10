// Package actuator is the operational side of the service: its health state and the handler
// that serves it.
package actuator

import "context"

// Status is the overall state of the service.
type Status string

// The states a Status can have.
const (
	StatusUp   Status = "UP"
	StatusDown Status = "DOWN"
)

// Contributor is a part of the service whose health counts for the whole service, e.g. the
// NATS consumer.
type Contributor interface {
	IsHealthy(ctx context.Context) bool
}

// HealthService reports the service as up while all its contributors are healthy.
type HealthService struct {
	contributors []Contributor
}

// NewHealthService returns a HealthService over the contributors.
func NewHealthService(contributors ...Contributor) *HealthService {
	return &HealthService{contributors: contributors}
}

// Check returns StatusDown as soon as one contributor is unhealthy, otherwise StatusUp.
func (s *HealthService) Check(ctx context.Context) Status {
	for _, contributor := range s.contributors {
		if !contributor.IsHealthy(ctx) {
			return StatusDown
		}
	}
	return StatusUp
}
