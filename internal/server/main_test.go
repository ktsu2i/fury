package server

import (
	"os"
	"testing"
	"time"
)

func TestMain(m *testing.M) {
	// Fast timers so loops and heartbeats run within a test. They are set
	// before any test starts, so no goroutine reads them while they change.
	heartbeat = 20 * time.Millisecond
	watchInterval = 20 * time.Millisecond
	syncTick = 20 * time.Millisecond
	os.Exit(m.Run())
}
