package health

// StatusResponse represents the response payload for GET /api/v1/health.
type StatusResponse struct {
	Status   string `json:"status"`
	Service  string `json:"service"`
	Env      string `json:"env"`
	Database string `json:"database"`
	TimeUTC  string `json:"time_utc"`
}
