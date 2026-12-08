package handler

import (
	"context"
	"sync"
)

type deferredUsageRecordKey struct{}

type deferredUsageEntry struct {
	commit  func()
	abandon func()
}

// deferredUsageRecord holds mandatory usage-record tasks captured during async
// image generation until object-storage offload and task persistence succeed.
// If offload or task storage fails, Abandon releases any held inflight balance
// reservations without charging the caller.
type deferredUsageRecord struct {
	mu      sync.Mutex
	sealed  bool
	entries []deferredUsageEntry
}

func withDeferredUsageRecord(ctx context.Context) (context.Context, *deferredUsageRecord) {
	d := &deferredUsageRecord{}
	return context.WithValue(ctx, deferredUsageRecordKey{}, d), d
}

func deferredUsageRecordFromContext(ctx context.Context) *deferredUsageRecord {
	if ctx == nil {
		return nil
	}
	d, _ := ctx.Value(deferredUsageRecordKey{}).(*deferredUsageRecord)
	return d
}

// Defer registers a prepared billing submission to execute only when Commit is
// called. Returns false if this collector has already been committed or
// abandoned, signaling the caller to execute immediately.
func (d *deferredUsageRecord) Defer(commit, abandon func()) bool {
	if d == nil || commit == nil {
		return false
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.sealed {
		return false
	}
	d.entries = append(d.entries, deferredUsageEntry{commit: commit, abandon: abandon})
	return true
}

// Commit executes every deferred billing submission once. Safe to pair with
// defer d.Abandon(); subsequent Commit or Abandon calls become no-ops.
func (d *deferredUsageRecord) Commit() {
	if d == nil {
		return
	}
	d.mu.Lock()
	if d.sealed {
		d.mu.Unlock()
		return
	}
	d.sealed = true
	entries := d.entries
	d.entries = nil
	d.mu.Unlock()

	for _, entry := range entries {
		if entry.commit != nil {
			entry.commit()
		}
	}
}

// Abandon discards all deferred billing submissions without charging and
// releases their held inflight reservations. Idempotent and safe after Commit.
func (d *deferredUsageRecord) Abandon() {
	if d == nil {
		return
	}
	d.mu.Lock()
	if d.sealed {
		d.mu.Unlock()
		return
	}
	d.sealed = true
	entries := d.entries
	d.entries = nil
	d.mu.Unlock()

	for _, entry := range entries {
		if entry.abandon != nil {
			entry.abandon()
		}
	}
}
