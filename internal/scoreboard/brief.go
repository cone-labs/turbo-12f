package scoreboard

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/cone-labs/turbo-12f/internal/spec"
)

//go:embed testdata/briefs/*.json
var briefFS embed.FS

type Brief struct {
	ID      string            `json:"id"`
	Kind    string            `json:"kind"`
	Request string            `json:"request"`
	Mode    string            `json:"mode"`
	Persona map[string]string `json:"persona"`
}

const defaultKey = "default"

var Modes = []string{"daily", "technical", "business"}

func Briefs() ([]Brief, error) { return LoadBriefs(briefFS, "testdata/briefs") }

func LoadBriefs(fsys fs.FS, dir string) ([]Brief, error) {
	names, err := fs.Glob(fsys, path.Join(dir, "*.json"))
	if err != nil {
		return nil, err
	}
	sort.Strings(names)
	var out []Brief
	seen := map[string]string{}
	for _, name := range names {
		data, err := fs.ReadFile(fsys, name)
		if err != nil {
			return nil, err
		}
		var b Brief
		dec := json.NewDecoder(strings.NewReader(string(data)))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&b); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		if err := b.Validate(); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		if prev, ok := seen[b.ID]; ok {
			return nil, fmt.Errorf("%s: brief id %q already used by %s", name, b.ID, prev)
		}
		seen[b.ID] = name
		out = append(out, b)
	}
	return out, nil
}

func FindBrief(briefs []Brief, id string) (Brief, error) {
	for _, b := range briefs {
		if b.ID == id {
			return b, nil
		}
	}
	ids := make([]string, len(briefs))
	for i, b := range briefs {
		ids[i] = b.ID
	}
	return Brief{}, fmt.Errorf("no brief %q (known: %s)", id, strings.Join(ids, ", "))
}

func (b Brief) Validate() error {
	if !spec.ValidID(b.ID) {
		return fmt.Errorf("brief id %q is not lower-case words joined by dashes", b.ID)
	}
	if strings.TrimSpace(b.Request) == "" {
		return fmt.Errorf("brief %s: request is empty", b.ID)
	}
	if !slices.Contains(Modes, b.Mode) {
		return fmt.Errorf("brief %s: mode %q is not one of %s", b.ID, b.Mode, strings.Join(Modes, ", "))
	}
	for _, key := range spec.ProductDefiningKeys {
		s, ok := b.Persona[key]
		if !ok {
			return fmt.Errorf("brief %s: persona has no answer for %s", b.ID, key)
		}
		if _, err := ParseAnswer(s); err != nil {
			return fmt.Errorf("brief %s: persona %s: %w", b.ID, key, err)
		}
	}
	for key, s := range b.Persona {
		if key != defaultKey && !slices.Contains(spec.MustHaveKeys, key) {
			return fmt.Errorf("brief %s: persona answers %q, which is not a must-have or %q", b.ID, key, defaultKey)
		}
		if _, err := ParseAnswer(s); err != nil {
			return fmt.Errorf("brief %s: persona %s: %w", b.ID, key, err)
		}
	}
	return nil
}

type AnswerKind string

const (
	PickRecommended AnswerKind = "pick-recommended"
	PickNth         AnswerKind = "pick-nth"
	OwnWords        AnswerKind = "own-words"
	HandBack        AnswerKind = "hand-back"
)

var AnswerKinds = []AnswerKind{PickRecommended, PickNth, OwnWords, HandBack}

type Answer struct {
	Kind AnswerKind
	N    int
	Text string
}

func ParseAnswer(s string) (Answer, error) {
	s = strings.TrimSpace(s)
	switch {
	case s == string(PickRecommended):
		return Answer{Kind: PickRecommended}, nil
	case s == string(HandBack):
		return Answer{Kind: HandBack}, nil
	case strings.HasPrefix(s, string(PickNth)+":"):
		n, err := strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(s, string(PickNth)+":")))
		if err != nil || n < 1 {
			return Answer{}, fmt.Errorf("%q: pick-nth needs a position of 1 or more", s)
		}
		return Answer{Kind: PickNth, N: n}, nil
	case strings.HasPrefix(s, string(OwnWords)+":"):
		text := strings.TrimSpace(strings.TrimPrefix(s, string(OwnWords)+":"))
		if text == "" {
			return Answer{}, fmt.Errorf("%q: own-words needs the words", s)
		}
		return Answer{Kind: OwnWords, Text: text}, nil
	}
	return Answer{}, fmt.Errorf("%q is not pick-recommended, pick-nth:N, own-words:TEXT or hand-back", s)
}

func (b Brief) AnswerFor(mustHave string) Answer {
	s, ok := b.Persona[mustHave]
	if !ok {
		s, ok = b.Persona[defaultKey]
	}
	if !ok {
		s = string(PickRecommended)
	}
	a, _ := ParseAnswer(s)
	return a
}
