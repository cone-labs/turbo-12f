package db

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"testing"
)

type stmtRow struct {
	text         string
	bytes, calls int64
}

type stmtFake struct {
	mu        sync.Mutex
	refuse    bool
	totals    int
	rows      []stmtRow
	bigResult string
}

func textArray(lit string) []string {
	lit = strings.TrimSuffix(strings.TrimPrefix(lit, `{"`), `"}`)
	return strings.Split(lit, `","`)
}

func (s *stmtFake) handler(_ int, body []byte, w http.ResponseWriter) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var q struct {
		Query  string
		Params []string
	}
	_ = json.Unmarshal(body, &q)
	switch {
	case strings.Contains(q.Query, "INSERT INTO db_statement_usage"):
		if s.refuse {
			w.WriteHeader(http.StatusBadRequest)
			io.WriteString(w, `{"message":"relation \"db_statement_usage\" does not exist","code":"42P01"}`)
			return
		}
		texts, sizes, counts := textArray(q.Params[2]), textArray(q.Params[3]), textArray(q.Params[4])
		for i := range texts {
			b, _ := strconv.ParseInt(sizes[i], 10, 64)
			n, _ := strconv.ParseInt(counts[i], 10, 64)
			s.rows = append(s.rows, stmtRow{texts[i], b, n})
		}
		io.WriteString(w, `{"command":"INSERT","rowCount":1,"fields":[],"rows":[]}`)
	case strings.Contains(q.Query, "INSERT INTO db_usage"):
		s.totals++
		io.WriteString(w, `{"command":"INSERT","rowCount":1,"fields":[],"rows":[]}`)
	case strings.Contains(q.Query, "FROM big"):
		io.WriteString(w, s.bigResult)
	case strings.Contains(q.Query, "FROM documents"):
		io.WriteString(w, `{"command":"SELECT","rowCount":1,"fields":[{"name":"kind","dataTypeID":25},{"name":"key","dataTypeID":25},{"name":"rev","dataTypeID":20},{"name":"doc","dataTypeID":3802},{"name":"updated_at","dataTypeID":1184}],"rows":[["`+q.Params[0]+`","`+q.Params[1]+`","3","{}","2026-12-01 00:00:00+00"]]}`)
	default:
		io.WriteString(w, okOne)
	}
}

func (s *stmtFake) byText() map[string]stmtRow {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := map[string]stmtRow{}
	for _, r := range s.rows {
		cur := out[r.text]
		cur.text, cur.bytes, cur.calls = r.text, cur.bytes+r.bytes, cur.calls+r.calls
		out[r.text] = cur
	}
	return out
}

func TestFlushSplitsTheTransferByStatementAndLeavesOutItsOwnWrites(t *testing.T) {
	f := &stmtFake{bigResult: fmt.Sprintf(`{"command":"SELECT","rowCount":1,"fields":[{"name":"doc","dataTypeID":25}],"rows":[["%s"]]}`, strings.Repeat("x", 5000))}
	_, c, _ := newFake(t, f.handler)
	m := NewMeter(c, SourceUI)
	ctx := context.Background()
	for range 3 {
		if _, err := c.Query(ctx, "SELECT 1"); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := c.Query(ctx, "SELECT doc\n\t  FROM big WHERE key = $1", "k"); err != nil {
		t.Fatal(err)
	}
	if err := m.Flush(ctx); err != nil {
		t.Fatal(err)
	}
	got := f.byText()
	small, big := got["SELECT 1"], got["SELECT doc FROM big WHERE key = $1"]
	if small.calls != 3 || small.bytes != 3*int64(len(okOne)) {
		t.Errorf("SELECT 1 = %+v, want 3 calls of %d bytes", small, len(okOne))
	}
	if big.calls != 1 || big.bytes != int64(len(f.bigResult)) {
		t.Errorf("the big read = %+v, want 1 call of %d bytes under its whitespace-collapsed text", big, len(f.bigResult))
	}
	if len(got) != 2 || small.bytes+big.bytes != c.Bytes() {
		t.Fatalf("statement rows %+v must be the reads and add up to the %d bytes read; the meter's own writes are not reads", got, c.Bytes())
	}
}

func TestARefusedStatementWriteKeepsTheDayTotalAndCarriesItsCounts(t *testing.T) {
	f := &stmtFake{refuse: true}
	_, c, _ := newFake(t, f.handler)
	m := NewMeter(c, SourceWorker)
	ctx := context.Background()
	for range 2 {
		if _, err := c.Query(ctx, "SELECT 1"); err != nil {
			t.Fatal(err)
		}
	}
	if err := m.Flush(ctx); err == nil {
		t.Fatal("a refused statement write must be reported")
	}
	if f.totals != 1 {
		t.Fatalf("the day's total must be saved even when the statement split is refused: %d total writes", f.totals)
	}
	if _, err := c.Query(ctx, "SELECT 1"); err != nil {
		t.Fatal(err)
	}
	f.mu.Lock()
	f.refuse = false
	f.mu.Unlock()
	if err := m.Flush(ctx); err != nil {
		t.Fatal(err)
	}
	if got := f.byText()["SELECT 1"]; got.calls != 3 || got.bytes != c.Bytes() {
		t.Fatalf("the next flush must carry the refused counts: %+v, read %d bytes", got, c.Bytes())
	}
}

func TestADocumentReadIsMeteredUnderItsKind(t *testing.T) {
	f := &stmtFake{}
	_, c, _ := newFake(t, f.handler)
	m := NewMeter(c, SourceUI)
	ctx := context.Background()
	for _, kind := range []string{"context-state", "context-state", "rollup-derived"} {
		if d, err := c.GetDoc(ctx, kind, "r-1"); err != nil || d.Kind != kind || d.Rev != 3 {
			t.Fatalf("GetDoc(%s) = %+v, %v", kind, d, err)
		}
	}
	if err := m.Flush(ctx); err != nil {
		t.Fatal(err)
	}
	got := f.byText()
	state, rollup := got["[context-state] "+getDocSQL], got["[rollup-derived] "+getDocSQL]
	if state.calls != 2 || rollup.calls != 1 || len(got) != 2 {
		t.Fatalf("document reads must be split by kind, got %+v", got)
	}
}

func TestStatementsPastTheCapShareOneRow(t *testing.T) {
	var tally stmtTally
	for i := range stmtTallyCap + 10 {
		tally.add(fmt.Sprintf("SELECT %d", i), 7)
	}
	held := tally.take()
	if len(held) != stmtTallyCap+1 {
		t.Fatalf("%d texts held, want the cap %d plus one shared row", len(held), stmtTallyCap)
	}
	if other := held[stmtTallyOther]; other.calls != 10 || other.bytes != 70 {
		t.Fatalf("the shared row = %+v, want the 10 texts past the cap", other)
	}
	if again := tally.take(); len(again) != 0 {
		t.Fatalf("take must empty the tally, left %d", len(again))
	}
}
