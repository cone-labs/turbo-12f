package rolecontext

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/huyle-gradion/turbo-12f/internal/record"
)

const (
	LiveTraceKind  = "live-trace"
	liveTraceEvery = 600 * time.Millisecond
	liveTraceLimit = 5 * time.Second
)

type liveTrace struct {
	Steps []TraceStep `json:"steps"`
}

func LiveSteps(home record.Home, req string) []TraceStep {
	ctx, cancel := context.WithTimeout(context.Background(), liveTraceLimit)
	defer cancel()
	doc, err := home.DB.GetDoc(ctx, LiveTraceKind, req)
	if err != nil {
		return nil
	}
	var live liveTrace
	if doc.Decode(&live) != nil {
		return nil
	}
	return live.Steps
}

func clearLiveSteps(home record.Home, req string) {
	ctx, cancel := context.WithTimeout(context.Background(), liveTraceLimit)
	defer cancel()
	if err := home.DB.DeleteDoc(ctx, LiveTraceKind, req); err != nil {
		slog.Debug("context: could not clear the live steps", "request", req, "error", err)
	}
}

type liveWriter struct {
	home record.Home
	req  string

	mu      sync.Mutex
	last    time.Time
	pending []TraceStep
	timer   *time.Timer
	closed  bool
}

func newLiveWriter(home record.Home, req string) *liveWriter {
	clearLiveSteps(home, req)
	return &liveWriter{home: home, req: req}
}

func (w *liveWriter) update(steps []TraceStep) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed {
		return
	}
	w.pending = namedSteps(steps)
	if wait := liveTraceEvery - time.Since(w.last); wait > 0 {
		if w.timer == nil {
			w.timer = time.AfterFunc(wait, w.flush)
		}
		return
	}
	w.flushLocked()
}

func (w *liveWriter) flush() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.flushLocked()
}

func (w *liveWriter) flushLocked() {
	w.timer = nil
	if w.closed || w.pending == nil {
		return
	}
	steps := w.pending
	w.pending = nil
	w.last = time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), liveTraceLimit)
	defer cancel()
	if _, err := w.home.DB.PutDoc(ctx, LiveTraceKind, w.req, liveTrace{Steps: steps}, -1); err != nil {
		slog.Debug("context: could not write the live steps", "request", w.req, "error", err)
	}
}

func (w *liveWriter) close() {
	w.mu.Lock()
	w.closed = true
	if w.timer != nil {
		w.timer.Stop()
	}
	w.mu.Unlock()
	clearLiveSteps(w.home, w.req)
}
