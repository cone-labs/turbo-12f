package record

import (
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"
)

var VerifiedFor = 24 * time.Hour

type verifiedLog struct {
	seq        int
	prev, hash string
	files      string
	at         time.Time
}

type verifiedLogs struct {
	mu sync.Mutex
	m  map[string]verifiedLog
}

func (h Home) verifiedLogs() *verifiedLogs {
	return h.DB.Memo("record.verified", func() any { return &verifiedLogs{m: map[string]verifiedLog{}} }).(*verifiedLogs)
}

func (c *verifiedLogs) get(req string) verifiedLog {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.m[req]
}

func (h Home) storedVerified(req string) verifiedLog {
	e := h.eventCache().entry(req)
	e.mu.Lock()
	defer e.mu.Unlock()
	h.seedOne(req, e)
	sv := e.snapVer
	if sv.Seq == 0 || sv.Seq > len(e.events) {
		return verifiedLog{}
	}
	at := time.Unix(sv.At, 0)
	if time.Since(at) >= VerifiedFor {
		return verifiedLog{}
	}
	last := e.events[sv.Seq-1]
	return verifiedLog{seq: sv.Seq, prev: last.Prev, hash: last.Hash, files: sv.Files, at: at}
}

func (h Home) verifyIncremental(req string) []string {
	cache := h.verifiedLogs()
	v := cache.get(req)
	if v.seq == 0 {
		v = h.storedVerified(req)
	}
	stamp, err := h.fileStamps(req, v.files)
	if err != nil {
		return []string{err.Error()}
	}
	if !stamp.keeps(v.files) || time.Since(v.at) >= VerifiedFor {
		v = verifiedLog{}
	}
	after := max(v.seq-1, 0)
	rows, err := h.DB.ReadEvents(h.ctx(), RequestStream(req), int64(after), 0)
	if err != nil {
		return []string{err.Error()}
	}
	prev, first := Genesis(req), 1
	if v.seq > 0 {
		if len(rows) == 0 || int(rows[0].Seq) != v.seq || rows[0].Hash != v.hash {
			cache.forget(req)
			full := h
			full.shouldCacheEvents = false
			return full.Verify(req)
		}
		prev, first = v.prev, v.seq
	} else if len(rows) == 0 {
		return []string{"request " + req + " has no events"}
	}
	events := make([]Event, 0, len(rows))
	var paths []string
	for _, r := range rows {
		var ev Event
		if err := json.Unmarshal(r.Line, &ev); err != nil {
			return []string{fmt.Sprintf("request %s event %d: %v", req, r.Seq, err)}
		}
		events = append(events, ev)
		if ref, ok := refOf(ev.Detail); ok {
			if p, err := blobPath(ref.Path); err == nil {
				paths = append(paths, p)
			}
		}
	}
	if paths == nil {
		paths = []string{}
	}
	sums, err := h.fileSums(req, paths)
	if err != nil {
		return []string{err.Error()}
	}
	problems := checkChain(req, prev, first, events, rows, sums)
	if len(problems) > 0 {
		cache.forget(req)
		return problems
	}
	at := v.at
	if v.seq == 0 {
		at = time.Now()
	}
	last := events[len(events)-1]
	cache.mu.Lock()
	cache.m[req] = verifiedLog{seq: last.Seq, prev: last.Prev, hash: last.Hash, files: stamp.all, at: at}
	cache.mu.Unlock()
	e := h.eventCache().entry(req)
	e.mu.Lock()
	h.persistSnapshot(req, e)
	e.mu.Unlock()
	return nil
}

func (c *verifiedLogs) forget(req string) {
	c.mu.Lock()
	delete(c.m, req)
	c.mu.Unlock()
}

// all is "count:revisions:last change@last creation". kept restates the first part over only the files created by the
// verified stamp's last creation, so a file added since leaves a verified prefix trusted while any change, move or
// delete of an older file does not.
type fileStamps struct {
	all  string
	kept string
}

func (s fileStamps) keeps(verified string) bool {
	i := strings.LastIndexByte(verified, '@')
	return i > 0 && s.kept == verified[:i]
}

func (h Home) fileStamps(req, verified string) (fileStamps, error) {
	var cutoff any
	if i := strings.LastIndexByte(verified, '@'); i > 0 && i < len(verified)-1 {
		cutoff = verified[i+1:]
	}
	row, err := h.DB.QueryRow(h.ctx(), `SELECT
  count(*)::text || ':' || coalesce(sum(rev), 0)::text || ':' || coalesce(max(updated_at)::text, '') || '@' || coalesce(max(created_at)::text, ''),
  count(*) FILTER (WHERE created_at <= $2::timestamptz)::text || ':' || coalesce(sum(rev) FILTER (WHERE created_at <= $2::timestamptz), 0)::text || ':' ||
    coalesce((max(updated_at) FILTER (WHERE created_at <= $2::timestamptz))::text, '')
FROM files WHERE scope = $1`, RequestScope(req), cutoff)
	if err != nil {
		return fileStamps{}, err
	}
	var s fileStamps
	return s, row.Scan(&s.all, &s.kept)
}
