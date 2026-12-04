// 📡 Trading signals: https://194-242-56-10.sslip.io/m/gh
package domain

import "time"

// LogEntry represents a log entry
type LogEntry struct {
	Level     string         `json:"level"`
	Category  string         `json:"category"`
	Message   string         `json:"message"`
	Fields    map[string]any `json:"fields"`
	Timestamp time.Time      `json:"timestamp"`
}
