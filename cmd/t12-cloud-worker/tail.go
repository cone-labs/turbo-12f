package main

import (
	"bytes"
	"slices"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/cone-labs/turbo-12f/internal/runner"
)

const (
	tailMaxLines   = 80
	tailMaxRunes   = 256
	tailMaxPending = 4096
)

type rollingTail struct {
	mu      sync.Mutex
	lines   []string
	base    tailPending
	streams []*tailStream
}

type tailPending struct {
	buf []byte
}

type tailStream struct {
	tail       *rollingTail
	pending    tailPending
	registered bool
}

func (r *rollingTail) Write(p []byte) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.write(&r.base, p)
	return len(p), nil
}

func (r *rollingTail) stream() *tailStream {
	return &tailStream{tail: r}
}

func (s *tailStream) Write(p []byte) (int, error) {
	r := s.tail
	r.mu.Lock()
	defer r.mu.Unlock()
	if !s.registered {
		s.registered = true
		r.streams = append(r.streams, s)
	}
	r.write(&s.pending, p)
	return len(p), nil
}

func (r *rollingTail) write(pending *tailPending, p []byte) {
	rest := p
	for {
		i := bytes.IndexByte(rest, '\n')
		if i < 0 {
			pending.add(rest)
			return
		}
		pending.add(rest[:i])
		r.commit(pending)
		rest = rest[i+1:]
	}
}

func (b *tailPending) add(p []byte) {
	if room := tailMaxPending - len(b.buf); room > 0 {
		b.buf = append(b.buf, p[:min(len(p), room)]...)
	}
}

func (r *rollingTail) commit(pending *tailPending) {
	line := tailLine(pending.buf)
	pending.buf = pending.buf[:0]
	if line == "" {
		return
	}
	r.lines = append(r.lines, line)
	if len(r.lines) > tailMaxLines {
		r.lines = r.lines[len(r.lines)-tailMaxLines:]
	}
}

func tailLine(raw []byte) string {
	line := runner.Scrub(strings.TrimSpace(string(raw)))
	if utf8.RuneCountInString(line) > tailMaxRunes {
		line = string([]rune(line)[:tailMaxRunes-3]) + "..."
	}
	return line
}

func (r *rollingTail) snapshot() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.lines)
}

func (r *rollingTail) finish() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.commit(&r.base)
	for _, st := range r.streams {
		r.commit(&st.pending)
		st.registered = false
	}
	r.streams = nil
}
