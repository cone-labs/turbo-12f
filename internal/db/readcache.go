package db

import (
	"sync"
	"time"
)

type cacheEntry[V any] struct {
	v       V
	isFound bool
	at      time.Time
}

type cacheCall struct {
	done chan struct{}
}

type ReadCache[V any] struct {
	mu       sync.Mutex
	m        map[string]cacheEntry[V]
	inflight map[string]*cacheCall
	drops    uint64
}

func CacheOf[V any](c *Client, name string) *ReadCache[V] {
	return c.Memo("readcache."+name, func() any { return new(ReadCache[V]) }).(*ReadCache[V])
}

func (c *ReadCache[V]) Load(key string, ttl time.Duration, read func() (V, bool, error)) (V, bool, error) {
	for {
		c.mu.Lock()
		if e, ok := c.m[key]; ok && time.Since(e.at) < ttl {
			c.mu.Unlock()
			return e.v, e.isFound, nil
		}
		if call, busy := c.inflight[key]; busy {
			c.mu.Unlock()
			<-call.done
			continue
		}
		call := &cacheCall{done: make(chan struct{})}
		if c.inflight == nil {
			c.inflight = map[string]*cacheCall{}
		}
		c.inflight[key] = call
		drops := c.drops
		c.mu.Unlock()

		v, found, err := read()

		c.mu.Lock()
		delete(c.inflight, key)
		if err == nil && drops == c.drops {
			c.store(key, v, found)
		}
		c.mu.Unlock()
		close(call.done)
		return v, found, err
	}
}

func (c *ReadCache[V]) Put(key string, v V, found bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.store(key, v, found)
}

func (c *ReadCache[V]) Drop(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.m, key)
	c.drops++
}

func (c *ReadCache[V]) store(key string, v V, found bool) {
	if c.m == nil {
		c.m = map[string]cacheEntry[V]{}
	}
	c.m[key] = cacheEntry[V]{v: v, isFound: found, at: time.Now()}
}
