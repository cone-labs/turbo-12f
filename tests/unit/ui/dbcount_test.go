package ui_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/huyle-gradion/turbo-12f/internal/access"
	"github.com/huyle-gradion/turbo-12f/internal/db"
	"github.com/huyle-gradion/turbo-12f/internal/record"
	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
	"github.com/huyle-gradion/turbo-12f/internal/uistate"
)

func rowCount(t *testing.T, acc access.Store, table string) int {
	t.Helper()
	res, err := acc.DB.Query(t.Context(), fmt.Sprintf(`SELECT count(*) FROM %s`, table))
	if err != nil {
		t.Fatal(err)
	}
	var n int
	if err := res.Row(0).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func corruptEvents(t *testing.T, h record.Home, id string) {
	t.Helper()
	_, err := h.DB.Exec(t.Context(),
		`INSERT INTO events (stream, seq, prev_hash, hash, line, doc) VALUES ($1, 1000, 'bad', 'bad', $2, '{}'::jsonb)`,
		"request:"+id, []byte("not json\n"))
	if err != nil {
		t.Fatal(err)
	}
}

func (a *app) putAgent(raw string) {
	a.t.Helper()
	if _, err := a.home.DB.PutDoc(a.t.Context(), uistate.KindAgent, "", json.RawMessage(raw), db.Any); err != nil {
		a.t.Fatal(err)
	}
}

func (a *app) clearAgent() {
	a.t.Helper()
	if err := a.home.DB.DeleteDoc(a.t.Context(), uistate.KindAgent, ""); err != nil {
		a.t.Fatal(err)
	}
}

func putState(t testing.TB, h record.Home, req string, raw []byte) {
	t.Helper()
	if _, err := h.DB.PutDoc(t.Context(), rolecontext.StateKind, req, json.RawMessage(raw), db.Any); err != nil {
		t.Fatal(err)
	}
}

func dropState(t testing.TB, h record.Home, req string) {
	t.Helper()
	if err := h.DB.DeleteDoc(t.Context(), rolecontext.StateKind, req); err != nil {
		t.Fatal(err)
	}
}

func repairEvents(t *testing.T, h record.Home, id string) {
	t.Helper()
	if _, err := h.DB.Batch(t.Context(),
		db.S(`SELECT set_config('t12.purge', 'on', true)`),
		db.S(`DELETE FROM events WHERE stream = $1 AND seq = 1000`, "request:"+id)); err != nil {
		t.Fatal(err)
	}
}

func operatorOf(st access.State) access.User {
	for _, u := range st.Users {
		if u.Operator {
			return u
		}
	}
	return access.User{}
}
