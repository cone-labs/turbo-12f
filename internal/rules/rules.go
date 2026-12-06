// Package rules stores team and project rules and renders the active ones for role prompts.
package rules

import (
	"cmp"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"slices"
	"strings"

	"github.com/huyle-gradion/turbo-12f/internal/access"
	"github.com/huyle-gradion/turbo-12f/internal/db"
)

const (
	DocKind          = "rule"
	ScopeTeam        = "team"
	ScopeProject     = "project"
	SeverityAdvisory = "advisory"
	SeverityBlocking = "blocking"
	MaxTitleLen      = 200
	MaxDescLen       = 4000
)

type Rule struct {
	ID             string `json:"id"`
	Scope          string `json:"scope"`
	ScopeID        string `json:"scopeId"`
	Title          string `json:"title"`
	Description    string `json:"description"`
	Severity       string `json:"severity"`
	Enabled        bool   `json:"enabled"`
	SourceProposal string `json:"sourceProposal,omitempty"`
	CreatedBy      string `json:"createdBy"`
	UpdatedBy      string `json:"updatedBy"`
	CreatedAt      string `json:"createdAt"`
	UpdatedAt      string `json:"updatedAt"`
}

func Prefix(scope, scopeID string) string { return scope + "/" + scopeID + "/" }

func Key(scope, scopeID, id string) string { return Prefix(scope, scopeID) + id }

func ValidID(id string) bool {
	if id == "" || len(id) > 64 || strings.Contains(id, "/") || strings.Contains(id, "..") {
		return false
	}
	for _, r := range id {
		if !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_') {
			return false
		}
	}
	return true
}

func NewID() (string, error) {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return "rule-" + hex.EncodeToString(b[:]), nil
}

// NormalTitle is the dedupe key of a rule title.
func NormalTitle(t string) string {
	return strings.TrimRight(strings.Join(strings.Fields(strings.ToLower(t)), " "), ".!")
}

// TitleID is the id of a rule saved from a title (closure lessons, "Save for team"): the same title always gets the
// same id, so two saves at once collide on db.Absent instead of writing the rule twice.
func TitleID(title string) string {
	sum := sha256.Sum256([]byte(NormalTitle(title)))
	return "rule-t-" + hex.EncodeToString(sum[:8])
}

func ValidSeverity(s string) bool { return s == SeverityAdvisory || s == SeverityBlocking }

// List returns the rules of one scope, oldest first.
func List(ctx context.Context, c *db.Client, scope, scopeID string) ([]Rule, error) {
	if c == nil {
		return []Rule{}, nil
	}
	docs, err := c.ListDocs(ctx, DocKind, Prefix(scope, scopeID))
	if err != nil {
		return nil, err
	}
	out := make([]Rule, 0, len(docs))
	for _, d := range docs {
		var r Rule
		if err := d.Decode(&r); err != nil {
			return nil, err
		}
		if r.Scope != scope || r.ScopeID != scopeID {
			continue
		}
		out = append(out, r)
	}
	slices.SortFunc(out, func(a, b Rule) int {
		return cmp.Or(cmp.Compare(a.CreatedAt, b.CreatedAt), cmp.Compare(a.ID, b.ID))
	})
	return out, nil
}

// Put writes r under its scope key; ifRev follows db.PutDoc (db.Any, db.Absent or a revision).
func Put(ctx context.Context, c *db.Client, r Rule, ifRev int64) (db.Doc, error) {
	return c.PutDoc(ctx, DocKind, Key(r.Scope, r.ScopeID, r.ID), r, ifRev)
}

// Active returns the enabled rules of the project's team followed by the enabled project rules.
// team may be empty when the project has no team.
func Active(ctx context.Context, c *db.Client, project, team string) ([]Rule, error) {
	var out []Rule
	if team != "" {
		rs, err := List(ctx, c, ScopeTeam, team)
		if err != nil {
			return nil, err
		}
		out = append(out, rs...)
	}
	if project != "" {
		rs, err := List(ctx, c, ScopeProject, project)
		if err != nil {
			return nil, err
		}
		out = append(out, rs...)
	}
	return slices.DeleteFunc(out, func(r Rule) bool { return !r.Enabled }), nil
}

// TeamOf returns the slug of the team that owns project, or "" when it has none.
func TeamOf(c *db.Client, project string) (string, error) {
	st, err := access.Open(c).Read()
	if err != nil {
		return "", err
	}
	if wt, ok := st.TeamOfProject(project); ok {
		return wt.Slug, nil
	}
	return "", nil
}

// ForProject resolves the project's team and returns its active rules.
func ForProject(ctx context.Context, c *db.Client, project string) ([]Rule, error) {
	if c == nil || project == "" {
		return nil, nil
	}
	team, err := TeamOf(c, project)
	if err != nil {
		return nil, err
	}
	return Active(ctx, c, project, team)
}

// Brief renders rules for a role prompt; empty when there are none.
func Brief(rs []Rule) string {
	if len(rs) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("## Team and project rules\n\nFollow these rules from past runs and the team. A blocking rule must hold; an advisory rule holds unless the requirements say otherwise.\n\n")
	for _, r := range rs {
		fmt.Fprintf(&b, "- [%s, %s] %s: %s\n", r.Scope, cmp.Or(r.Severity, SeverityAdvisory), r.Title, r.Description)
	}
	return b.String()
}
