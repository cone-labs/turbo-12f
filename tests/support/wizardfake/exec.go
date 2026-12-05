package wizardfake

import (
	"bytes"
	"fmt"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"github.com/huyle-gradion/turbo-12f/internal/wizard"
)

type Clock struct {
	mu  sync.Mutex
	now time.Time
}

func NewClock() *Clock { return &Clock{now: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)} }

func (c *Clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *Clock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

type Exec struct {
	State  string
	Env    map[string]string
	Ticks  int
	Clock  *Clock
	OnTick func(n int)
}

func (e *Exec) getenv(c wizard.Cmd) func(string) string {
	return func(k string) string {
		if v, ok := c.Env[k]; ok {
			return v
		}
		if k == "FAKE_STATE" {
			return e.State
		}
		return e.Env[k]
	}
}

func (e *Exec) known(c wizard.Cmd) error {
	if !slices.Contains(Programs, filepath.Base(c.Argv[0])) {
		return fmt.Errorf("exec: %q: executable file not found in $PATH", c.Argv[0])
	}
	return nil
}

func (e *Exec) Run(c wizard.Cmd) (wizard.Result, error) {
	if err := e.known(c); err != nil {
		return wizard.Result{}, err
	}
	var out, errOut bytes.Buffer
	code := Main(c.Argv[0], c.Argv[1:], c.Dir, e.getenv(c), &out, &errOut, func(time.Duration) {})
	return wizard.Result{Code: code, Stdout: out.String(), Stderr: errOut.String()}, nil
}

type proc struct {
	exec    *Exec
	code    int
	timeout int
	waited  int
}

func (e *Exec) Start(c wizard.Cmd) (wizard.Proc, error) {
	if err := e.known(c); err != nil {
		return nil, err
	}
	code := Main(c.Argv[0], c.Argv[1:], c.Dir, e.getenv(c), c.Stdout, c.Stderr, func(time.Duration) {})
	return &proc{exec: e, code: code, timeout: e.Ticks}, nil
}

func (p *proc) Wait(timeout time.Duration) bool {
	if p.timeout == 0 {
		return true
	}
	p.timeout--
	p.waited++
	p.exec.Clock.Advance(timeout)
	if p.exec.OnTick != nil {
		p.exec.OnTick(p.waited)
	}
	return false
}

func (p *proc) ExitCode() int { return p.code }
