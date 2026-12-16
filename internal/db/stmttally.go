package db

import (
	"strings"
	"sync"
	"unicode/utf8"
)

const (
	stmtTallyCap   = 500
	stmtTallyOther = "(other statements)"
	stmtTextMax    = 200
)

type stmtCount struct {
	bytes, calls int64
}

// stmtTally adds up response bytes per SQL text, so the meter can say which statements spend the database's
// transfer. It holds statement text only, never arguments. Dynamic SQL could produce endless distinct texts, so past
// stmtTallyCap of them the rest share one entry.
type stmtTally struct {
	mu sync.Mutex
	m  map[string]stmtCount
}

func (t *stmtTally) add(sql string, n int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.m == nil {
		t.m = map[string]stmtCount{}
	}
	e, ok := t.m[sql]
	if !ok && len(t.m) >= stmtTallyCap {
		sql = stmtTallyOther
		e = t.m[sql]
	}
	e.bytes += int64(n)
	e.calls++
	t.m[sql] = e
}

func (t *stmtTally) take() map[string]stmtCount {
	t.mu.Lock()
	defer t.mu.Unlock()
	m := t.m
	t.m = nil
	return m
}

func (t *stmtTally) putBack(m map[string]stmtCount) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.m == nil {
		t.m = make(map[string]stmtCount, len(m))
	}
	for sql, e := range m {
		cur := t.m[sql]
		cur.bytes += e.bytes
		cur.calls += e.calls
		t.m[sql] = cur
	}
}

// byText folds raw SQL texts that read the same once whitespace is collapsed and the text is cut to stmtTextMax.
func byText(m map[string]stmtCount) map[string]stmtCount {
	out := make(map[string]stmtCount, len(m))
	for sql, e := range m {
		k := strings.Join(strings.Fields(sql), " ")
		if len(k) > stmtTextMax {
			cut := stmtTextMax
			for cut > 0 && !utf8.RuneStart(k[cut]) {
				cut--
			}
			k = k[:cut] + "…"
		}
		cur := out[k]
		cur.bytes += e.bytes
		cur.calls += e.calls
		out[k] = cur
	}
	return out
}
