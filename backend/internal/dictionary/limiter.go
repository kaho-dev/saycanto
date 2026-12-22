package dictionary

import (
	"context"
	"errors"
	"fmt"
	"time"
)

const (
	// maxConcurrentWildcardScans is how many wildcard searches one server instance
	// runs at once. Each reads the whole database, so more would starve other requests.
	maxConcurrentWildcardScans = 2
	// wildcardSlotWait is how long an extra wildcard search waits for a free slot.
	wildcardSlotWait = time.Second
)

// ErrSearchBusy is returned when no wildcard slot came free in time.
var ErrSearchBusy = errors.New("wildcard search is busy, please try again")

// scanGate caps how many expensive scans run at once.
type scanGate struct {
	slots chan struct{}
	wait  time.Duration
}

func newScanGate(slots int, wait time.Duration) *scanGate {
	return &scanGate{slots: make(chan struct{}, slots), wait: wait}
}

// acquire takes a slot, waiting up to g.wait or until ctx ends. On success the
// caller must call release exactly once.
func (g *scanGate) acquire(ctx context.Context) (release func(), err error) {
	release = func() { <-g.slots }
	select {
	case g.slots <- struct{}{}:
		return release, nil
	default:
	}
	timer := time.NewTimer(g.wait)
	defer timer.Stop()
	select {
	case g.slots <- struct{}{}:
		return release, nil
	case <-timer.C:
		return nil, ErrSearchBusy
	case <-ctx.Done():
		return nil, fmt.Errorf("waiting for a wildcard search slot: %w", ctx.Err())
	}
}
