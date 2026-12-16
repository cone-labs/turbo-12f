package db_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/cone-labs/turbo-12f/internal/db"
	"github.com/cone-labs/turbo-12f/internal/db/dbtest"
)

func usageTables(t *testing.T, c *db.Client) {
	t.Helper()
	for _, f := range []string{"schema/migrations/0016_db_usage.sql", "schema/migrations/0023_db_statement_usage.sql"} {
		ddl, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := c.Exec(context.Background(), string(ddl)); err != nil {
			t.Fatal(err)
		}
	}
}

func TestStatementRowsInPostgresAddUpToTheBytesRead(t *testing.T) {
	c := dbtest.Scratch(t)
	ctx := context.Background()
	usageTables(t, c)
	m := db.NewMeter(c, db.SourceWorker)
	for range 2 {
		if _, err := c.Query(ctx, "SELECT repeat('x', 3000)"); err != nil {
			t.Fatal(err)
		}
		if err := m.Flush(ctx); err != nil {
			t.Fatal(err)
		}
	}
	read := c.Bytes()
	res, err := c.Query(ctx, `SELECT sum(bytes)::bigint, sum(calls)::bigint, sum(calls) FILTER (WHERE statement = 'SELECT repeat(''x'', 3000)')::bigint FROM db_statement_usage WHERE source = 'worker'`)
	if err != nil {
		t.Fatal(err)
	}
	var bytes, calls, repeats int64
	if err := res.Row(0).Scan(&bytes, &calls, &repeats); err != nil {
		t.Fatal(err)
	}
	if bytes != read || repeats != 2 {
		t.Fatalf("statement rows hold %d bytes (%d calls, %d of the repeat), want the %d bytes read and both repeats", bytes, calls, repeats, read)
	}
}

func TestMeterUpsertsIntoDBUsage(t *testing.T) {
	c := dbtest.Scratch(t)
	ctx := context.Background()
	usageTables(t, c)
	if _, ok, err := db.ReadUsage(ctx, c, time.Now()); err != nil || ok {
		t.Fatalf("an empty table is unknown, not zero: ok=%v err=%v", ok, err)
	}

	m := db.NewMeter(c, db.SourceUI)
	readSome := func() {
		for range 4 {
			if _, err := c.Query(ctx, "SELECT repeat('x', 1000)"); err != nil {
				t.Fatal(err)
			}
		}
	}
	readSome()
	if err := m.Flush(ctx); err != nil {
		t.Fatal(err)
	}
	readSome()
	if err := m.Flush(ctx); err != nil {
		t.Fatal(err)
	}
	read, calls := c.Bytes(), c.Calls()
	if _, err := c.Exec(ctx, `INSERT INTO db_usage (day, source, bytes, calls) VALUES (now() AT TIME ZONE 'UTC', 'worker', 5, 2)`); err != nil {
		t.Fatal(err)
	}
	u, ok, err := db.ReadUsage(ctx, c, time.Now())
	if err != nil || !ok {
		t.Fatalf("ReadUsage: ok=%v err=%v", ok, err)
	}
	if u.TodayBytes != read+5 || u.MonthBytes != read+5 || u.TodayCalls != calls+2 {
		t.Errorf("usage = %+v, want %d bytes today and in the month and %d calls", u, read+5, calls+2)
	}
	res, err := c.Query(ctx, `SELECT count(*) FROM db_usage WHERE source = 'ui'`)
	if err != nil {
		t.Fatal(err)
	}
	var rows int
	if err := res.Row(0).Scan(&rows); err != nil || rows != 1 {
		t.Fatalf("two flushes of a day are one row: rows=%d err=%v", rows, err)
	}
}
