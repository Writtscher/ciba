// Package health holds the health state of the service. It knows nothing about HTTP.
package health

import "context"

// Status is the overall state of the service.
type Status string

const (
	StatusUp   Status = "UP"
	StatusDown Status = "DOWN"
)

// Connection is a dependency the service needs, e.g. the NATS connection.
type Connection interface {
	IsConnected() bool
}

// Service reports the service as up while all its connections are up.
type Service struct {
	connections []Connection
}

func NewService(connections ...Connection) *Service {
	return &Service{connections: connections}
}

func (s *Service) Check(_ context.Context) Status {
	for _, connection := range s.connections {
		if !connection.IsConnected() {
			return StatusDown
		}
	}
	return StatusUp
}
