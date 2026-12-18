package config

import "time"

// PR sync interval bounds for fury.yaml pr_sync.interval.
const (
	DefaultPRSyncInterval = 3 * time.Minute
	MinPRSyncInterval     = 2 * time.Minute
	MaxPRSyncInterval     = 5 * time.Minute
)
