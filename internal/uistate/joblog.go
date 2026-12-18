package uistate

import (
	"bytes"
	"context"
	"sync"
	"time"

	"github.com/cone-labs/turbo-12f/internal/db"
)

func JobLogStream(key string) string { return "job-log:" + key }

const (
	logFlushEvery = time.Second
	logFlushLines = 200
)

type LogWriter struct {
	insert  func(lines []string) error
	onError func(error)

	flushMu sync.Mutex

	mu       sync.Mutex
	base     LogStream
	streams  []*LogStream
	lines    []string
	isClosed bool
	stop     chan struct{}
	done     chan struct{}
}

type LogStream struct {
	w       *LogWriter
	partial []byte
}

func (s Store) NewLogWriter(key string, onError func(error)) *LogWriter {
	stream := JobLogStream(key)
	insert := func(lines []string) error {
		_, err := s.DB.Exec(context.Background(), `
INSERT INTO log_entries (stream, line)
SELECT $1, jsonb_build_object('text', t) FROM unnest($2::text[]) WITH ORDINALITY AS u(t, n) ORDER BY n`,
			stream, db.TextArray(lines))
		return err
	}
	return newLogWriter(insert, onError)
}

func newLogWriter(insert func([]string) error, onError func(error)) *LogWriter {
	w := &LogWriter{insert: insert, onError: onError, stop: make(chan struct{}), done: make(chan struct{})}
	w.base.w = w
	go w.loop()
	return w
}

func (w *LogWriter) loop() {
	defer close(w.done)
	t := time.NewTicker(logFlushEvery)
	defer t.Stop()
	for {
		select {
		case <-t.C:
			w.flush()
		case <-w.stop:
			return
		}
	}
}

func (w *LogWriter) Stream() *LogStream {
	s := &LogStream{w: w}
	w.mu.Lock()
	w.streams = append(w.streams, s)
	w.mu.Unlock()
	return s
}

func (w *LogWriter) Write(p []byte) (int, error) { return w.base.Write(p) }

func (s *LogStream) Write(p []byte) (int, error) {
	w := s.w
	w.mu.Lock()
	s.partial = append(s.partial, p...)
	for {
		i := bytes.IndexByte(s.partial, '\n')
		if i < 0 {
			break
		}
		w.lines = append(w.lines, string(s.partial[:i]))
		s.partial = s.partial[i+1:]
	}
	full := len(w.lines) >= logFlushLines
	w.mu.Unlock()
	if full {
		w.flush()
	}
	return len(p), nil
}

func (w *LogWriter) flush() {
	w.flushMu.Lock()
	defer w.flushMu.Unlock()
	w.mu.Lock()
	lines := w.lines
	w.lines = nil
	w.mu.Unlock()
	if len(lines) == 0 {
		return
	}
	if err := w.insert(lines); err != nil && w.onError != nil {
		w.onError(err)
	}
}

func (w *LogWriter) Close() error {
	w.mu.Lock()
	if w.isClosed {
		w.mu.Unlock()
		return nil
	}
	w.isClosed = true
	for _, s := range append([]*LogStream{&w.base}, w.streams...) {
		if len(s.partial) > 0 {
			w.lines = append(w.lines, string(s.partial))
			s.partial = nil
		}
	}
	w.mu.Unlock()
	close(w.stop)
	<-w.done
	w.flush()
	return nil
}
