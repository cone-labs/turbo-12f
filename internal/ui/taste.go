package ui

import (
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/huyle-gradion/turbo-12f/internal/access"
	"github.com/huyle-gradion/turbo-12f/internal/approvals"
	"github.com/huyle-gradion/turbo-12f/internal/observer"
	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// The Observer's read of a person, and the ways the person teaches it: warm-up games, corrections, and a tap on each
// decision it made. See access/taste.go for what an axis is and how a reading is formed.

type tasteReason struct {
	Note   string  `json:"note"`
	Source string  `json:"source"`
	Value  float64 `json:"value"`
}

type tasteTrait struct {
	ID         string        `json:"id"`
	Label      string        `json:"label"`
	Low        string        `json:"low"`
	High       string        `json:"high"`
	Score      float64       `json:"score"`
	Confidence float64       `json:"confidence"`
	Signals    int           `json:"signals"`
	Lean       string        `json:"lean"`
	Sentence   string        `json:"sentence"`
	Said       string        `json:"said"`
	Why        []tasteReason `json:"why"`
	Sources    []tasteSource `json:"sources"`
}

// tasteSource is what one kind of evidence says about an axis: its weighted mean and how much weight stands behind it.
type tasteSource struct {
	Source string  `json:"source"`
	Value  float64 `json:"value"`
	Weight float64 `json:"weight"`
}

type tasteOption struct {
	ID    string            `json:"id"`
	Title string            `json:"title"`
	Hint  string            `json:"hint,omitempty"`
	Style map[string]string `json:"style,omitempty"`
}

type tasteRound struct {
	ID      string        `json:"id"`
	Prompt  string        `json:"prompt"`
	Options []tasteOption `json:"options"`
}

type tasteGame struct {
	ID      string       `json:"id"`
	Kind    string       `json:"kind"`
	Title   string       `json:"title"`
	Blurb   string       `json:"blurb"`
	Seconds int          `json:"seconds"`
	Pick    int          `json:"pick,omitempty"`
	Rounds  []tasteRound `json:"rounds"`
}

type tastePage struct {
	Traits     []tasteTrait      `json:"traits"`
	Portrait   []string          `json:"portrait"`
	Known      float64           `json:"known"`
	Games      []tasteGame       `json:"games"`
	Plays      map[string]string `json:"plays"`
	Voice      []string          `json:"voice"`
	Favourites []string          `json:"favourites"`
}

func tasteGames() []tasteGame {
	out := []tasteGame{}
	for _, g := range access.Games() {
		tg := tasteGame{ID: g.ID, Kind: g.Kind, Title: g.Title, Blurb: g.Blurb, Seconds: g.Seconds, Pick: g.Pick, Rounds: []tasteRound{}}
		for _, r := range g.Rounds {
			tr := tasteRound{ID: r.ID, Prompt: r.Prompt, Options: make([]tasteOption, len(r.Options))}
			for i, o := range r.Options {
				tr.Options[i] = tasteOption{ID: o.ID, Title: o.Title, Hint: o.Hint, Style: o.Style}
			}
			tg.Rounds = append(tg.Rounds, tr)
		}
		out = append(out, tg)
	}
	return out
}

func tasteOf(p access.UserProfile) tastePage {
	page := tastePage{Traits: []tasteTrait{}, Portrait: nonNil(p.Portrait()), Known: p.Known(), Games: tasteGames(),
		Plays: p.Plays, Voice: nonNil(p.Voice), Favourites: nonNil(p.FavouriteTags())}
	if page.Plays == nil {
		page.Plays = map[string]string{}
	}
	for _, r := range p.Readings() {
		t := tasteTrait{ID: r.Axis.ID, Label: r.Axis.Label, Low: r.Axis.Low, High: r.Axis.High, Score: r.Score,
			Confidence: r.Confidence, Signals: r.Signals, Lean: r.Lean, Why: []tasteReason{}, Sources: evidenceBySource(p, r.Axis.ID)}
		if r.Confidence >= 0.25 {
			switch r.Lean {
			case access.LeanLow:
				t.Sentence = access.Sentence(r.Axis.ID, false)
			case access.LeanHigh:
				t.Sentence = access.Sentence(r.Axis.ID, true)
			}
		}
		t.Said = p.SaidOf(r.Axis.ID)
		for _, s := range p.Why(r.Axis.ID, 4) {
			t.Why = append(t.Why, tasteReason{Note: s.Note, Source: s.Source, Value: s.Value})
		}
		page.Traits = append(page.Traits, t)
	}
	return page
}

func evidenceBySource(p access.UserProfile, axis string) []tasteSource {
	out := []tasteSource{}
	for _, s := range p.Sources(axis) {
		out = append(out, tasteSource{Source: s.Source, Value: s.Value, Weight: s.Weight})
	}
	return out
}

// habitsOf counts what the person already does: answers to questions, commands they decided, and what they wrote.
func (s *Server) habitsOf(email string) (access.Habits, error) {
	var h access.Habits
	answers, err := s.answersOf(email)
	if err != nil {
		return h, err
	}
	for _, a := range answers {
		if a.Recommended {
			h.Recommended++
			if a.Followed {
				h.Followed++
			}
		}
	}
	decided, err := approvals.Recent(s.Home, 200, func(a approvals.Approval) (bool, error) {
		return a.Decision != nil && !a.Decision.Observer && strings.EqualFold(a.Decision.By, email), nil
	})
	if err != nil {
		return h, err
	}
	for _, a := range decided {
		if a.Decision.Decision == approvals.Allow {
			h.Allowed++
		} else {
			h.Denied++
		}
	}
	ids, err := s.Home.Requests()
	if err != nil {
		return h, err
	}
	slices.Reverse(ids)
	// What the Observer wrote for the person in a conversation is not how the person writes.
	entries, err := s.observerEntries()
	if err != nil {
		return h, err
	}
	actedFor := map[string]bool{}
	for _, e := range entries {
		if strings.EqualFold(e.For, email) && (e.Chosen == observer.ActAnswer || e.Chosen == observer.ActDecideForMe || e.Chosen == observer.ActConfirm) {
			actedFor[e.Request] = true
		}
	}
	for _, id := range ids[:min(len(ids), learnedScan)] {
		if actedFor[id] {
			continue
		}
		opener, err := access.Opener(s.Home, id)
		if err != nil || !strings.EqualFold(strings.TrimPrefix(opener, "person:"), email) {
			continue
		}
		c, err := rolecontext.View(s.Home, id)
		if err != nil {
			continue
		}
		for _, m := range c.Messages {
			if m.From == "person" && strings.TrimSpace(m.Text) != "" {
				h.Messages = append(h.Messages, m.Text)
			}
		}
	}
	return h, nil
}

// learnHabits reads the person's habits into their profile and returns it. Reading twice changes nothing.
func (s *Server) learnHabits(email string) (access.UserProfile, error) {
	prof, _, err := s.Access.ReadProfile(email)
	if err != nil {
		return prof, err
	}
	habits, err := s.habitsOf(email)
	if err != nil {
		return prof, err
	}
	sigs := habits.Signals()
	if len(sigs) == 0 || prof.Has(sigs) {
		return prof, nil
	}
	return s.Access.EditTaste(email, func(p *access.UserProfile, at string) error { return p.AddSignals(at, sigs...) })
}

// learnHabitsEvery is how long a person's habits are left alone between two reads of the taste page.
const learnHabitsEvery = 30 * time.Second

// observerTaste serves the page every open tab polls: it re-learns habits at most once per learnHabitsEvery per person.
// shortcut: the memory of when is per process, so a restart relearns.
func (s *Server) observerTaste(w http.ResponseWriter, _ *http.Request, v viewer) {
	key := strings.ToLower(v.User.Email)
	s.learnedMu.Lock()
	fresh := time.Since(s.learnedAt[key]) < learnHabitsEvery
	if !fresh {
		if s.learnedAt == nil {
			s.learnedAt = map[string]time.Time{}
		}
		s.learnedAt[key] = time.Now()
	}
	s.learnedMu.Unlock()
	var prof access.UserProfile
	var err error
	if fresh {
		prof, _, err = s.Access.ReadProfile(v.User.Email)
	} else {
		prof, err = s.learnHabits(v.User.Email)
	}
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, tasteOf(prof))
}

type playResponse struct {
	Noticed []string       `json:"noticed"`
	Guesses []access.Guess `json:"guesses"`
	Stats   []access.Stat  `json:"stats"`
	Taste   tastePage      `json:"taste"`
}

func (s *Server) observerPlay(w http.ResponseWriter, r *http.Request, v viewer) {
	r.Body = http.MaxBytesReader(w, r.Body, maxProfileBodyBytes)
	if err := r.ParseForm(); err != nil {
		deny(w, http.StatusBadRequest, "could not read the form")
		return
	}
	game := r.PostFormValue("game")
	in := access.PlayInput{Picks: map[string]string{}, Sample: r.PostFormValue("sample")}
	for _, p := range r.PostForm["pick"] {
		if round, letter, ok := strings.Cut(p, ":"); ok {
			in.Picks[round] = letter
		}
	}
	for _, p := range r.PostForm["pump"] {
		n, err := strconv.Atoi(p)
		if err != nil {
			deny(w, http.StatusBadRequest, "pumps are whole numbers")
			return
		}
		in.Pumps = append(in.Pumps, n)
	}
	for _, p := range r.PostForm["popped"] {
		in.Popped = append(in.Popped, p == "1")
	}
	res, err := access.Play(game, in)
	if err != nil {
		s.tasteFailure(w, err)
		return
	}
	prof, err := s.Access.RecordPlay(v.User.Email, game, res)
	if err != nil {
		s.tasteFailure(w, err)
		return
	}
	writeJSON(w, http.StatusOK, playResponse{Noticed: nonNil(res.Noticed), Guesses: nonNil(res.Guesses), Stats: nonNil(res.Stats), Taste: tasteOf(prof)})
}

// observerSelf lets the person correct one reading: "this is me" (high or low) or "not me" (forget it).
func (s *Server) observerSelf(w http.ResponseWriter, r *http.Request, v viewer) {
	r.Body = http.MaxBytesReader(w, r.Body, maxProfileBodyBytes)
	if err := r.ParseForm(); err != nil {
		deny(w, http.StatusBadRequest, "could not read the form")
		return
	}
	axis := r.PostFormValue("axis")
	prof, err := s.Access.EditTaste(v.User.Email, func(p *access.UserProfile, at string) error {
		switch r.PostFormValue("is") {
		case "low":
			return p.SetSelf(at, axis, -1)
		case "high":
			return p.SetSelf(at, axis, 1)
		case "middle":
			return p.SayMiddle(at, axis)
		}
		return errors.Join(access.ErrBadInput, errors.New("choose low, high or middle"))
	})
	if err != nil {
		s.tasteFailure(w, err)
		return
	}
	writeJSON(w, http.StatusOK, tasteOf(prof))
}

// observerVerdict records the person's tap on one decision the Observer made for them.
func (s *Server) observerVerdict(w http.ResponseWriter, r *http.Request, v viewer) {
	r.Body = http.MaxBytesReader(w, r.Body, maxProfileBodyBytes)
	if err := r.ParseForm(); err != nil {
		deny(w, http.StatusBadRequest, "could not read the form")
		return
	}
	id, err := strconv.ParseInt(r.PostFormValue("id"), 10, 64)
	verdict := r.PostFormValue("verdict")
	if err != nil || (verdict != observer.VerdictRight && verdict != observer.VerdictWrong) {
		deny(w, http.StatusBadRequest, "send the decision's id and a verdict of right or wrong")
		return
	}
	entries, err := s.observerEntries()
	if err != nil {
		s.fail(w, err)
		return
	}
	i := slices.IndexFunc(entries, func(e observer.Entry) bool { return e.ID == id })
	if i < 0 {
		deny(w, http.StatusNotFound, "that decision is not in the Observer's log")
		return
	}
	e := entries[i]
	if !strings.EqualFold(e.For, v.User.Email) {
		deny(w, http.StatusForbidden, "only the person it decided for may judge a decision")
		return
	}
	right := verdict == observer.VerdictRight
	if err := observer.WriteVerdict(s.Home, observer.Verdict{ID: id, Verdict: verdict, Would: strings.TrimSpace(r.PostFormValue("would")), By: v.User.Email}); err != nil {
		s.fail(w, err)
		return
	}
	if _, err := s.Access.EditTaste(v.User.Email, func(p *access.UserProfile, at string) error {
		return p.AddSignals(at, access.VerdictSignals(string(e.Chosen), right, id)...)
	}); err != nil {
		s.tasteFailure(w, err)
		return
	}
	okJSON(w)
}

func (s *Server) tasteFailure(w http.ResponseWriter, err error) {
	if errors.Is(err, access.ErrBadInput) || errors.Is(err, access.ErrBadEmail) {
		deny(w, http.StatusBadRequest, err.Error())
		return
	}
	s.fail(w, err)
}

// observerGuess records the person's answer to one guess the Observer made after a warm-up.
func (s *Server) observerGuess(w http.ResponseWriter, r *http.Request, v viewer) {
	r.Body = http.MaxBytesReader(w, r.Body, maxProfileBodyBytes)
	if err := r.ParseForm(); err != nil {
		deny(w, http.StatusBadRequest, "could not read the form")
		return
	}
	high, answer := r.PostFormValue("high") == "true", r.PostFormValue("answer")
	if r.PostFormValue("high") != "true" && r.PostFormValue("high") != "false" || (answer != "yes" && answer != "no") {
		deny(w, http.StatusBadRequest, "send high (true or false) and answer (yes or no)")
		return
	}
	prof, err := s.Access.EditTaste(v.User.Email, func(p *access.UserProfile, at string) error {
		return p.AnswerGuess(at, r.PostFormValue("axis"), high, answer == "yes")
	})
	if err != nil {
		s.tasteFailure(w, err)
		return
	}
	writeJSON(w, http.StatusOK, tasteOf(prof))
}
