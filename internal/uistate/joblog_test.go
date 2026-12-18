package uistate

import (
	"slices"
	"sync"
	"testing"
	"time"
)

func TestConcurrentFlushesInsertBatchesInOrder(t *testing.T) {
	entered := make(chan struct{})
	release := make(chan struct{})
	var (
		mu    sync.Mutex
		calls int
		order []string
	)
	insert := func(lines []string) error {
		mu.Lock()
		calls++
		first := calls == 1
		mu.Unlock()
		if first {
			close(entered)
			<-release
		}
		mu.Lock()
		order = append(order, lines[0])
		mu.Unlock()
		return nil
	}
	w := newLogWriter(insert, func(err error) { t.Error(err) })

	batch := func(prefix string) []byte {
		var b []byte
		for range logFlushLines {
			b = append(b, prefix...)
			b = append(b, '\n')
		}
		return b
	}
	var writers sync.WaitGroup
	writers.Go(func() { _, _ = w.Write(batch("first")) })
	<-entered
	secondDone := make(chan struct{})
	writers.Go(func() {
		defer close(secondDone)
		_, _ = w.Write(batch("second"))
	})
	select {
	case <-secondDone:
	case <-time.After(50 * time.Millisecond):
	}
	close(release)
	writers.Wait()
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if want := []string{"first", "second"}; !slices.Equal(order, want) {
		t.Fatalf("batches inserted as %v, want %v", order, want)
	}
}
