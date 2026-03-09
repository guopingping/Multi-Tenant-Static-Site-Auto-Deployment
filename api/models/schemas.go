package models

import "time"

type DeployResponse struct {
	Tenant     string    `json:"tenant"`
	URL        string    `json:"url"`
	Status     string    `json:"status"`
	DeployedAt time.Time `json:"deployed_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type SiteInfo struct {
	Tenant     string    `json:"tenant"`
	URL        string    `json:"url"`
	DeployedAt time.Time `json:"deployed_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type SitesListResponse struct {
	Sites []SiteInfo `json:"sites"`
	Total int        `json:"total"`
}

type HealthResponse struct {
	Status string `json:"status"`
}

type ErrorResponse struct {
	Detail string `json:"detail"`
}
