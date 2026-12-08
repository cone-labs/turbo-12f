package rolecontext

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/huyle-gradion/turbo-12f/internal/record"
)

const (
	// LiveTraceKind is the document kind that holds a running turn's steps, keyed by request.
	LiveTraceKind  = "live-trace"
	liveTraceEvery = 600 * time.Millisecond
	liveTraceLimit = 5 * time.Second
)

type liveTrace struct {
	Steps []TraceStep `json:"steps"`
}

// LiveSteps is what the factory's agent has done so far in the turn it is working on, or nothing when no turn is
// running. It is read from the shared database, so a page served by any process sees a turn run by any other.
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

// liveWriter keeps the live steps in the database while a turn runs. It writes at most once every liveTraceEvery:
// each write moves the conversation's revision, which is what makes an open page fetch it again.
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

// close ends the live view: the steps now belong to the reply, or to nothing if the turn failed.
func (w *liveWriter) close() {
	w.mu.Lock()
	w.closed = true
	if w.timer != nil {
		w.timer.Stop()
	}
	w.mu.Unlock()
	clearLiveSteps(w.home, w.req)
}
