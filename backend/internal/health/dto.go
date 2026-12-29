package health

// DBPoolStats exposes Go sql.DB connection pool metrics (test environment only).
type DBPoolStats struct {
	MaxOpenConnections int   `json:"max_open_connections"`
	OpenConnections    int   `json:"open_connections"`
	InUse              int   `json:"in_use"`
	Idle               int   `json:"idle"`
	WaitCount          int64 `json:"wait_count"`
	WaitDurationMs     int64 `json:"wait_duration_ms"`
}

// StatusResponse represents the response payload for GET /api/v1/health.
type StatusResponse struct {
	Status   string       `json:"status"`
	Service  string       `json:"service"`
	Env      string       `json:"env"`
	Database string       `json:"database"`
	TimeUTC  string       `json:"time_utc"`
	DBPool   *DBPoolStats `json:"db_pool,omitempty"`
}
