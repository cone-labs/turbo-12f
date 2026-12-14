package ui_test

import (
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/cone-labs/turbo-12f/internal/ui"
)

func TestTheObserverLoopSurvivesAPanicInATick(t *testing.T) {
	t.Parallel()
	a := newApp(t)
	var ticks atomic.Int32
	second := make(chan struct{})
	srv := &ui.Server{
		Home: a.home, Access: a.acc, BaseURL: base, Log: a.log,
		Observer: ui.Observer{
			Every: 10 * time.Millisecond,
			OnTick: func() {
				switch ticks.Add(1) {
				case 1:
					panic("tick exploded")
				case 2:
					close(second)
				}
			},
		},
	}
	t.Cleanup(srv.Close)
	a.srv = srv.Handler()
	waitSignal(t, second, 10*time.Second, "the observer loop stopped after a panicking tick")
	if log := a.log.String(); !strings.Contains(log, "observer tick: panic: tick exploded") {
		t.Fatalf("log = %q, want the recovered panic named", log)
	}
}
