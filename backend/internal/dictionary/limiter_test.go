package dictionary

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestScanGate(t *testing.T) {
	ctx := context.Background()
	mustAcquire := func(t *testing.T, g *scanGate) func() {
		t.Helper()
		release, err := g.acquire(ctx)
		if err != nil {
			t.Fatalf("acquire: %v", err)
		}
		return release
	}
	// waiter queues for a slot and reports how that ended.
	waiter := func(ctx context.Context, g *scanGate) <-chan error {
		done := make(chan error, 1)
		go func() {
			release, err := g.acquire(ctx)
			if err == nil {
				release()
			}
			done <- err
		}()
		return done
	}
	stillWaiting := func(t *testing.T, done <-chan error) {
		t.Helper()
		select {
		case err := <-done:
			t.Fatalf("expected to be waiting, got %v", err)
		default:
		}
	}

	t.Run("an extra request is told it is busy", func(t *testing.T) {
		g := newScanGate(2, 0)
		defer mustAcquire(t, g)()
		defer mustAcquire(t, g)()
		if _, err := g.acquire(ctx); !errors.Is(err, ErrSearchBusy) {
			t.Fatalf("want ErrSearchBusy, got %v", err)
		}
	})

	t.Run("a waiting request proceeds when a slot frees", func(t *testing.T) {
		g := newScanGate(1, time.Hour)
		release := mustAcquire(t, g)
		done := waiter(ctx, g)
		stillWaiting(t, done)
		release()
		if err := <-done; err != nil {
			t.Fatalf("waiter: %v", err)
		}
	})

	t.Run("cancelling gives up the place", func(t *testing.T) {
		g := newScanGate(1, time.Hour)
		release := mustAcquire(t, g)
		cancelled, cancel := context.WithCancel(ctx)
		done := waiter(cancelled, g)
		cancel()
		if err := <-done; !errors.Is(err, context.Canceled) {
			t.Fatalf("want context.Canceled, got %v", err)
		}
		release()
		mustAcquire(t, g)() // nobody is left holding it
	})
}

func TestServiceWildcardLimit(t *testing.T) {
	ctx := context.Background()
	entered := make(chan struct{})
	svc := NewService(&mockRepo{
		searchFn: func(ctx context.Context, q SearchQuery) ([]Entry, error) {
			return []Entry{{ID: "a"}}, nil
		},
		wildcardFn: func(ctx context.Context, q SearchQuery) ([]Entry, TypeCounts, error) {
			switch q.Query {
			case "fail*":
				return nil, TypeCounts{}, errors.New("boom")
			case "hold*": // scans until the client goes away
				entered <- struct{}{}
				<-ctx.Done()
				return nil, TypeCounts{}, ctx.Err()
			}
			return nil, TypeCounts{}, nil
		},
	}).(*serviceImpl)
	svc.wildcards.wait = 0
	search := func(ctx context.Context, q string) error {
		_, err := svc.Search(ctx, SearchQuery{Query: q})
		return err
	}

	// A failed scan frees its slot.
	for range maxConcurrentWildcardScans + 1 {
		if err := search(ctx, "fail*"); err == nil || errors.Is(err, ErrSearchBusy) {
			t.Fatalf("want the repository error, got %v", err)
		}
	}

	scanCtx, cancel := context.WithCancel(ctx)
	done := make(chan error)
	for range maxConcurrentWildcardScans {
		go func() { done <- search(scanCtx, "hold*") }()
		<-entered
	}
	if err := search(ctx, "w*"); !errors.Is(err, ErrSearchBusy) {
		t.Errorf("extra wildcard search: want ErrSearchBusy, got %v", err)
	}
	for _, q := range []string{"water", "what?", "nei hou", "水"} {
		if err := search(ctx, q); err != nil {
			t.Errorf("%q while all slots are taken: %v", q, err)
		}
	}
	if err := search(ctx, "*"); !errors.Is(err, ErrInvalidPattern) {
		t.Errorf("invalid pattern: want ErrInvalidPattern, got %v", err)
	}

	cancel()
	for range maxConcurrentWildcardScans {
		if err := <-done; !errors.Is(err, context.Canceled) {
			t.Errorf("cancelled scan: got %v", err)
		}
	}
	if err := search(ctx, "w*"); err != nil {
		t.Errorf("after cancellation: %v", err)
	}
}
