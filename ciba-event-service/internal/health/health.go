// Package health holds the health state of the service. It knows nothing about HTTP.
package health

import "context"

// Status is the overall state of the service.
type Status string

const (
	StatusUp   Status = "UP"
	StatusDown Status = "DOWN"
)

// Service reports the service as up while it runs. Checks of dependencies such as NATS belong
// here once the service has them.
type Service struct{}

func NewService() *Service {
	return &Service{}
}

func (s *Service) Check(_ context.Context) Status {
	return StatusUp
}
