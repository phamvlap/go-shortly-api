package response

import "time"

type HealthResponse struct {
	Status string `json:"status" example:"healthy"`
}

type LiveResponse struct {
	Status    string    `json:"status" example:"alive"`
	Timestamp time.Time `json:"timestamp"`
}

type DependencyStatus struct {
	Name   string  `json:"name" example:"postgres"`
	Status string  `json:"status" example:"up"`
	Error  *string `json:"error"`
}

type ReadyResponse struct {
	Status       string             `json:"status" example:"ready"`
	Dependencies []DependencyStatus `json:"dependencies"`
	Timestamp    time.Time          `json:"timestamp"`
}
