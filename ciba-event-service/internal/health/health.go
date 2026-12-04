// Package health holds the health state of the service. It knows nothing about HTTP.
package health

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

// Service reports the service as up while all its contributors are healthy.
type Service struct {
	contributors []Contributor
}

func NewService(contributors ...Contributor) *Service {
	return &Service{contributors: contributors}
}

func (s *Service) Check(_ context.Context) Status {
	for _, contributor := range s.contributors {
		if !contributor.IsHealthy() {
			return StatusDown
		}
	}
	return StatusUp
}
