package main

// Generates docs/ (Swagger 2.0) from the swag comments on main and the handlers.
//go:generate go tool swag init --generalInfo main.go --parseInternal --outputTypes go,json,yaml
//go:generate go tool swag fmt
