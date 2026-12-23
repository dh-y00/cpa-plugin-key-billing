package billing

import (
	"time"
)

type PluginLogLevel string

const (
	PluginLogDebug PluginLogLevel = "debug"
	PluginLogInfo  PluginLogLevel = "info"
	PluginLogError PluginLogLevel = "error"
)

const PluginLogRetention = 30 * 24 * time.Hour

type PluginLog struct {
	ID      int64          `json:"id"`
	At      time.Time      `json:"at"`
	Level   PluginLogLevel `json:"level"`
	Message string         `json:"message"`
}

type PluginLogQuery struct {
	Levels   []PluginLogLevel
	BeforeID int64
	Limit    int
	Since    time.Time
}

type PluginLogPage struct {
	Entries      []PluginLog            `json:"entries"`
	LevelCounts  map[PluginLogLevel]int `json:"level_counts"`
	NextBeforeID int64                  `json:"next_before_id,omitempty"`
}

// Permission-only build: even errors and debug messages can contain request data.
func (s *Store) AddPluginLog(level PluginLogLevel, format string, args ...any) {}

func (s *Store) PluginLogsPage(query PluginLogQuery) (PluginLogPage, error) {
	retention := s.Now().Add(-PluginLogRetention)
	if query.Since.IsZero() || query.Since.Before(retention) {
		query.Since = retention
	}
	return withRepository(s, func(repo Repository) (PluginLogPage, error) {
		return repo.PluginLogsPage(query)
	})
}

func (s *Store) ClearPluginLogs() (int, error) {
	return withRepository(s, func(repo Repository) (int, error) {
		return repo.ClearPluginLogs()
	})
}
