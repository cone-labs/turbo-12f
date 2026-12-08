package observer

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/huyle-gradion/turbo-12f/internal/db"
	"github.com/huyle-gradion/turbo-12f/internal/record"
)

const VerdictKind = "observer-verdict"

const (
	VerdictRight = "right"
	VerdictWrong = "wrong"
)

// A Verdict is the person's one-tap judgement of one decision the Observer made for them: right call, or not me,
// and what they would have done. It is kept apart from the decision, which is never rewritten.
type Verdict struct {
	ID      int64  `json:"id"`
	Verdict string `json:"verdict"`
	Would   string `json:"would,omitempty"`
	By      string `json:"by"`
	At      string `json:"at"`
}

func WriteVerdict(h record.Home, v Verdict) error {
	if v.Verdict != VerdictRight && v.Verdict != VerdictWrong {
		return fmt.Errorf("a verdict is %q or %q", VerdictRight, VerdictWrong)
	}
	v.At = time.Now().UTC().Format(time.RFC3339)
	_, err := h.DB.PutDoc(context.Background(), VerdictKind, strconv.FormatInt(v.ID, 10), v, db.Any)
	return err
}

func ReadVerdicts(h record.Home) (map[int64]Verdict, error) {
	docs, err := h.DB.ListDocs(context.Background(), VerdictKind, "")
	if err != nil {
		return nil, err
	}
	out := make(map[int64]Verdict, len(docs))
	for _, d := range docs {
		var v Verdict
		if err := d.Decode(&v); err != nil {
			return nil, fmt.Errorf("the verdict %s is unreadable: %w", d.Key, err)
		}
		out[v.ID] = v
	}
	return out, nil
}
