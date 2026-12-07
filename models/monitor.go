// models/monitor.go
package models

import "time"

type MonitorStatus string

const (
	MonitorUp     MonitorStatus = "up"
	MonitorDown   MonitorStatus = "down"
	MonitorPaused MonitorStatus = "paused"
)

type Monitor struct {
	ID              int64         `json:"id"`
	Name            string        `json:"name"`
	URL             string        `json:"url"`
	IntervalSeconds int64         `json:"interval_seconds" db:",default"`
	Status          MonitorStatus `json:"status" db:",default"`
	LastLatencyMs   *int64        `json:"last_latency_ms"`
	LastCheckedAt   *time.Time    `json:"last_checked_at"`
	CreatedAt       time.Time     `json:"created_at"`
	UpdatedAt       time.Time     `json:"updated_at"`

	Checks []Check `json:"checks,omitzero" model:"has_many"`
}

type Check struct {
	ID         int64     `json:"id"`
	MonitorID  int64     `json:"monitor_id"`
	StatusCode int64     `json:"status_code"`
	LatencyMs  int64     `json:"latency_ms"`
	OK         bool      `json:"ok"`
	Error      *string   `json:"error"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`

	Monitor *Monitor `json:"monitor,omitzero" model:"belongs_to"`
}