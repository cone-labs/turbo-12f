package neonlocal

import (
	"context"
	"sync"
	"time"

	"github.com/cone-labs/turbo-12f/internal/db/pgwire"
)

const (
	idlePerKey  = 16
	idleTimeout = 60 * time.Second
)

type pool struct {
	network, addr string
	sem           chan struct{}
	mu            sync.Mutex
	idle          map[string][]idleConn
	isClosed      bool
}

type idleConn struct {
	c    *pgwire.Conn
	when time.Time
}

func newPool(network, addr string, limit int) *pool {
	return &pool{network: network, addr: addr, sem: make(chan struct{}, limit), idle: map[string][]idleConn{}}
}

func (p *pool) get(ctx context.Context, spec connSpec) (*pgwire.Conn, error) {
	select {
	case p.sem <- struct{}{}:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	key := spec.key()
	for {
		c := p.pop(key)
		if c == nil {
			break
		}
		if c.Alive() {
			return c, nil
		}
		_ = c.Close()
	}
	c, err := pgwire.Dial(ctx, pgwire.Config{
		Network: p.network, Addr: p.addr, User: spec.User, Password: spec.Password, Database: spec.Database,
		Params: p.startupParams(spec),
	})
	if err != nil {
		<-p.sem
		return nil, err
	}
	return c, nil
}

func (p *pool) startupParams(spec connSpec) map[string]string {
	m := map[string]string{
		"application_name": "t12-neon-local",
		"TimeZone":         "GMT", // Neon's default; timestamptz text then carries +00, as the client's parsers expect
		"DateStyle":        "ISO, MDY",
		"IntervalStyle":    "postgres",
		"bytea_output":     "hex",
	}
	for k, v := range spec.Params {
		m[k] = v
	}
	return m
}

func (p *pool) pop(key string) *pgwire.Conn {
	p.mu.Lock()
	defer p.mu.Unlock()
	list := p.idle[key]
	for len(list) > 0 {
		ic := list[len(list)-1]
		list = list[:len(list)-1]
		p.idle[key] = list
		if time.Since(ic.when) < idleTimeout {
			return ic.c
		}
		go ic.c.Close()
	}
	return nil
}

func resetSession(ctx context.Context, c *pgwire.Conn) error {
	return c.Simple(ctx, "DISCARD ALL")
}

func (p *pool) put(spec connSpec, c *pgwire.Conn) {
	defer func() { <-p.sem }()
	if c.Broken() || c.InTx() {
		_ = c.Close()
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := resetSession(ctx, c); err != nil {
		_ = c.Close()
		return
	}
	key := spec.key()
	p.mu.Lock()
	if !p.isClosed && len(p.idle[key]) < idlePerKey {
		p.idle[key] = append(p.idle[key], idleConn{c, time.Now()})
		p.mu.Unlock()
		return
	}
	p.mu.Unlock()
	_ = c.Close()
}

func (p *pool) close() {
	p.mu.Lock()
	p.isClosed = true
	idle := p.idle
	p.idle = map[string][]idleConn{}
	p.mu.Unlock()
	for _, list := range idle {
		for _, ic := range list {
			_ = ic.c.Close()
		}
	}
}
