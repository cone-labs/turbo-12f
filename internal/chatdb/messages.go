package chatdb

import (
	"context"
	crand "crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/huyle-gradion/turbo-12f/internal/db"
)

const (
	FromPerson  = "person"
	FromFactory = "factory"
)

type Delivery string

const (
	Delivered Delivery = ""
	Queued    Delivery = "queued"
	Failed    Delivery = "failed"
)

const (
	MaxAttempts = 8
	ClaimLease  = 2 * time.Minute
)

type Image struct {
	Name     string `json:"name"`
	MIMEType string `json:"mimeType"`
	Bytes    int    `json:"bytes"`
	File     string `json:"file"`
}

type Message struct {
	Pos       int64
	Request   string
	Key       string
	From      string
	Turn      int
	Writer    string
	Text      string
	At        time.Time
	Took      int64
	Images    json.RawMessage
	Questions json.RawMessage
	Answers   json.RawMessage
	Delivery  Delivery
	Attempts  int
	FirstTry  time.Time
	LastError string
}

type Draft struct {
	Request string
	Key     string
	Writer  string
	Text    string
	At      time.Time
}

const messageCols = `pos, request_id, key, author, coalesce(turn, 0), writer, body, sent_at, took_s, images, questions, answers,
  delivered_at IS NOT NULL, attempts, coalesce(first_try_at, 'epoch'::timestamptz), last_error`

func scanMessage(r db.Row) (Message, error) {
	var (
		m         Message
		delivered bool
	)
	if err := r.Scan(&m.Pos, &m.Request, &m.Key, &m.From, &m.Turn, &m.Writer, &m.Text, &m.At, &m.Took, &m.Images, &m.Questions, &m.Answers,
		&delivered, &m.Attempts, &m.FirstTry, &m.LastError); err != nil {
		return Message{}, err
	}
	switch {
	case delivered || m.From == FromFactory:
		m.Delivery = Delivered
	case m.Attempts >= MaxAttempts:
		m.Delivery = Failed
	default:
		m.Delivery = Queued
	}
	return m, nil
}

func newKey() string {
	var b [8]byte
	_, _ = crand.Read(b[:])
	return "m-" + hex.EncodeToString(b[:])
}

func (s *Store) Post(ctx context.Context, d Draft) (Message, error) {
	if err := s.ready(ctx); err != nil {
		return Message{}, err
	}
	if d.Request == "" || d.Text == "" {
		return Message{}, errors.New("chatdb: a message needs a conversation and text")
	}
	if d.Key == "" {
		d.Key = newKey()
	}
	if d.At.IsZero() {
		d.At = time.Now()
	}
	res, err := s.db.Batch(ctx,
		db.S(`INSERT INTO chat_messages (request_id, key, author, writer, body, sent_at) VALUES ($1::text, $2::text, 'person', $3::text, $4::text, $5::timestamptz)
ON CONFLICT (request_id, key) DO NOTHING`, d.Request, d.Key, d.Writer, d.Text, d.At),
		db.S(`SELECT `+messageCols+` FROM chat_messages WHERE request_id = $1::text AND key = $2::text`, d.Request, d.Key))
	if err != nil {
		return Message{}, err
	}
	if res[1].Len() == 0 {
		return Message{}, db.ErrNotFound
	}
	return scanMessage(res[1].Row(0))
}

func (s *Store) Transcript(ctx context.Context, request string) ([]Message, error) {
	if err := s.ready(ctx); err != nil {
		return nil, err
	}
	res, err := s.db.Query(ctx, `SELECT `+messageCols+` FROM chat_messages WHERE request_id = $1::text AND discarded_at IS NULL
ORDER BY turn NULLS LAST, CASE author WHEN 'person' THEN 0 ELSE 1 END, pos`, request)
	if err != nil {
		return nil, err
	}
	return db.Collect(res, scanMessage)
}

func (s *Store) Queued(ctx context.Context, request string) ([]Message, error) {
	if err := s.ready(ctx); err != nil {
		return nil, err
	}
	res, err := s.db.Query(ctx, `SELECT `+messageCols+` FROM chat_messages
WHERE request_id = $1::text AND author = 'person' AND delivered_at IS NULL AND discarded_at IS NULL ORDER BY pos`, request)
	if err != nil {
		return nil, err
	}
	return db.Collect(res, scanMessage)
}

const AdoptWindow = time.Hour

func (s *Store) Unplaced(ctx context.Context, request string) ([]Message, error) {
	if err := s.ready(ctx); err != nil {
		return nil, err
	}
	res, err := s.db.Query(ctx, `SELECT `+messageCols+` FROM chat_messages
WHERE request_id = $1::text AND author = 'person' AND turn IS NULL AND discarded_at IS NULL
  AND (delivered_at IS NULL OR delivered_at > now() - make_interval(secs => $2::int)) ORDER BY pos`, request, int(AdoptWindow/time.Second))
	if err != nil {
		return nil, err
	}
	return db.Collect(res, scanMessage)
}

func (s *Store) Has(ctx context.Context, request string) (bool, error) {
	if err := s.ready(ctx); err != nil {
		return false, err
	}
	res, err := s.db.Query(ctx, `SELECT 1 FROM chat_messages WHERE request_id = $1::text AND discarded_at IS NULL LIMIT 1`, request)
	if err != nil {
		return false, err
	}
	return res.Len() > 0, nil
}

type Entry struct {
	From      string
	Turn      int
	Writer    string
	Text      string
	At        time.Time
	Took      int64
	Images    json.RawMessage
	Questions json.RawMessage
	Answers   json.RawMessage
}

func (s *Store) Mirror(ctx context.Context, request string, entries []Entry) (changed int, err error) {
	if len(entries) == 0 {
		return 0, nil
	}
	if err := s.ready(ctx); err != nil {
		return 0, err
	}
	var stmts []db.Stmt
	for _, e := range entries {
		if e.Turn <= 0 || (e.From != FromPerson && e.From != FromFactory) {
			return 0, fmt.Errorf("chatdb: cannot mirror %s turn %d of %s", e.From, e.Turn, request)
		}
		at := e.At
		if at.IsZero() {
			at = time.Unix(0, 0)
		}
		if e.From == FromPerson {
			stmts = append(stmts, db.S(`UPDATE chat_messages SET turn = $2::int, images = coalesce($4::jsonb, '[]'), answers = coalesce($5::jsonb, '[]'),
  took_s = $6::int, delivered_at = coalesce(delivered_at, now()), claimed_at = NULL
WHERE pos = (SELECT q.pos FROM chat_messages q
  WHERE q.request_id = $1::text AND q.author = 'person' AND q.turn IS NULL AND q.discarded_at IS NULL AND q.first_try_at IS NOT NULL AND q.body = $3::text
    AND NOT EXISTS (SELECT 1 FROM chat_messages t WHERE t.request_id = $1::text AND t.author = 'person' AND t.turn = $2::int)
  ORDER BY q.pos LIMIT 1)`, request, e.Turn, e.Text, e.Images, e.Answers, e.Took))
		}
		stmts = append(stmts, db.S(`INSERT INTO chat_messages (request_id, key, author, turn, writer, body, sent_at, took_s, images, questions, answers, delivered_at)
VALUES ($1::text, $2::text, $3::text, $4::int, $5::text, $6::text, $7::timestamptz, $8::int, coalesce($9::jsonb, '[]'), coalesce($10::jsonb, '[]'), coalesce($11::jsonb, '[]'), now())
ON CONFLICT (request_id, author, turn) WHERE turn IS NOT NULL DO UPDATE SET
  writer = coalesce(nullif(chat_messages.writer, ''), EXCLUDED.writer),
  body = EXCLUDED.body,
  sent_at = CASE WHEN chat_messages.author = 'factory' THEN EXCLUDED.sent_at ELSE chat_messages.sent_at END,
  took_s = EXCLUDED.took_s, images = EXCLUDED.images, questions = EXCLUDED.questions, answers = EXCLUDED.answers,
  delivered_at = coalesce(chat_messages.delivered_at, EXCLUDED.delivered_at)
WHERE chat_messages.body IS DISTINCT FROM EXCLUDED.body OR chat_messages.took_s IS DISTINCT FROM EXCLUDED.took_s
  OR chat_messages.images IS DISTINCT FROM EXCLUDED.images OR chat_messages.questions IS DISTINCT FROM EXCLUDED.questions
  OR chat_messages.answers IS DISTINCT FROM EXCLUDED.answers OR chat_messages.delivered_at IS NULL
  OR (chat_messages.author = 'factory' AND chat_messages.sent_at IS DISTINCT FROM EXCLUDED.sent_at)`,
			request, e.From[:1]+strconv.Itoa(e.Turn), e.From, e.Turn, e.Writer, e.Text, at, e.Took, e.Images, e.Questions, e.Answers))
	}
	res, err := s.db.Batch(ctx, stmts...)
	for _, r := range res {
		changed += int(r.Affected)
	}
	return changed, err
}

func (s *Store) Pending(ctx context.Context, limit int) ([]Message, error) {
	if err := s.ready(ctx); err != nil {
		return nil, err
	}
	res, err := s.db.Query(ctx, `SELECT `+messageCols+` FROM chat_messages
WHERE author = 'person' AND delivered_at IS NULL AND discarded_at IS NULL AND attempts < $1::int
  AND (claimed_at IS NULL OR claimed_at < now() - make_interval(secs => $2::int))
ORDER BY pos LIMIT $3::int`, MaxAttempts, int(ClaimLease/time.Second), limit)
	if err != nil {
		return nil, err
	}
	return db.Collect(res, scanMessage)
}

func (s *Store) Claim(ctx context.Context, m Message) (claimed Message, ok bool, err error) {
	res, err := s.db.Exec(ctx, `UPDATE chat_messages SET claimed_at = now(), first_try_at = coalesce(first_try_at, now()), attempts = attempts + 1
WHERE request_id = $1::text AND key = $2::text AND author = 'person' AND delivered_at IS NULL AND discarded_at IS NULL
  AND (claimed_at IS NULL OR claimed_at < now() - make_interval(secs => $3::int))
RETURNING `+messageCols, m.Request, m.Key, int(ClaimLease/time.Second))
	if err != nil {
		return Message{}, false, err
	}
	if res.Len() == 0 {
		return Message{}, false, nil
	}
	claimed, err = scanMessage(res.Row(0))
	return claimed, err == nil, err
}

func (s *Store) markDelivered(ctx context.Context, m Message) error {
	_, err := s.db.ExecIdem(ctx, `UPDATE chat_messages SET delivered_at = coalesce(delivered_at, now()), claimed_at = NULL, last_error = ''
WHERE request_id = $1::text AND key = $2::text`, m.Request, m.Key)
	return err
}

func (s *Store) release(ctx context.Context, m Message, cause error) error {
	_, err := s.db.Exec(ctx, `UPDATE chat_messages SET claimed_at = NULL, last_error = $3::text,
  attempts = CASE WHEN $4::boolean THEN greatest(attempts - 1, 0) ELSE attempts END
WHERE request_id = $1::text AND key = $2::text AND delivered_at IS NULL`, m.Request, m.Key, cause.Error(), Down(cause))
	return err
}

func (s *Store) Discard(ctx context.Context, m Message, cause error) error {
	_, err := s.db.ExecIdem(ctx, `UPDATE chat_messages SET discarded_at = now(), claimed_at = NULL, last_error = $3::text
WHERE request_id = $1::text AND key = $2::text AND delivered_at IS NULL`, m.Request, m.Key, cause.Error())
	return err
}

type Sender func(ctx context.Context, m Message) error

func (s *Store) Deliver(ctx context.Context, m Message, send Sender) (delivered bool, err error) {
	cm, ok, err := s.Claim(ctx, m)
	if err != nil || !ok {
		return false, err
	}
	if sendErr := send(ctx, cm); sendErr != nil {
		rel, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
		defer cancel()
		_ = s.release(rel, cm, sendErr)
		return false, sendErr
	}
	mark, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	return true, s.markDelivered(mark, cm)
}

func (s *Store) Drain(ctx context.Context, send Sender) (int, error) {
	queued, err := s.Pending(ctx, 50)
	if err != nil {
		return 0, err
	}
	var (
		done    int
		stalled = map[string]bool{}
	)
	for _, m := range queued {
		if stalled[m.Request] {
			continue
		}
		ok, err := s.Deliver(ctx, m, send)
		if ok {
			done++
		}
		if err != nil {
			if Down(err) {
				return done, err
			}
			stalled[m.Request] = true
		}
	}
	return done, nil
}
