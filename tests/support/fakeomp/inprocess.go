package fakeomp

import (
	"io"
	"strings"
	"sync"
	"time"

	"github.com/cone-labs/turbo-12f/internal/omprpc"
)

type Clock struct {
	mu     sync.Mutex
	now    time.Time
	timers []timer
}

type timer struct {
	at time.Time
	ch chan time.Time
}

func NewClock() *Clock { return &Clock{now: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)} }

func (c *Clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *Clock) After(d time.Duration) <-chan time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	ch := make(chan time.Time, 1)
	if d <= 0 {
		ch <- c.now
		return ch
	}
	c.timers = append(c.timers, timer{c.now.Add(d), ch})
	return ch
}

func (c *Clock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
	kept := c.timers[:0]
	for _, t := range c.timers {
		if t.at.After(c.now) {
			kept = append(kept, t)
			continue
		}
		t.ch <- c.now
	}
	c.timers = kept
}

type Starter struct {
	sleep func(time.Duration)
	mu    sync.Mutex
	procs []*Process
}

func InProcess(sleep func(time.Duration)) *Starter {
	if sleep == nil {
		sleep = func(time.Duration) {}
	}
	return &Starter{sleep: sleep}
}

func (s *Starter) Procs() []*Process {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]*Process(nil), s.procs...)
}

type Process struct {
	stdin      *io.PipeWriter
	stdout     *io.PipeReader
	stderr     *io.PipeReader
	inR        *io.PipeReader
	outW, errW *io.PipeWriter
	killed     chan struct{}
	done       chan struct{}
	code       int

	mu        sync.Mutex
	wasKilled bool
}

func (s *Starter) Start(argv []string, _ string, env []string) (omprpc.Proc, error) {
	vars := map[string]string{}
	for _, kv := range env {
		if k, v, ok := strings.Cut(kv, "="); ok {
			vars[k] = v
		}
	}
	p := &Process{killed: make(chan struct{}), done: make(chan struct{})}
	p.inR, p.stdin = io.Pipe()
	p.stdout, p.outW = io.Pipe()
	p.stderr, p.errW = io.Pipe()
	go func() {
		p.code = run(argv[1:], func(k string) string { return vars[k] }, p.inR, p.outW, p.errW, s.sleep, nil, p.killed)
		if p.Killed() {
			p.code = -9
		}
		p.inR.Close()
		p.outW.Close()
		p.errW.Close()
		close(p.done)
	}()
	s.mu.Lock()
	s.procs = append(s.procs, p)
	s.mu.Unlock()
	return p, nil
}

func (p *Process) Stdin() io.WriteCloser { return p.stdin }
func (p *Process) Stdout() io.Reader     { return p.stdout }
func (p *Process) Stderr() io.Reader     { return p.stderr }

func (p *Process) Close() {
	_ = p.stdout.Close()
	_ = p.stderr.Close()
}

func (p *Process) Wait() int {
	<-p.done
	return p.code
}

func (p *Process) Kill() {
	p.mu.Lock()
	defer p.mu.Unlock()
	select {
	case <-p.done:
		return
	case <-p.killed:
		return
	default:
	}
	p.wasKilled = true
	close(p.killed)
	p.inR.Close()
	p.outW.CloseWithError(io.ErrClosedPipe)
	p.errW.CloseWithError(io.ErrClosedPipe)
}

func (p *Process) Killed() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.wasKilled
}
