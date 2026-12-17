package scoreboard

import (
	"path/filepath"
	"testing"

	"github.com/cone-labs/turbo-12f/internal/spec"
)

func weighedChange() spec.Change {
	pick := func(text, quote string) spec.MustHave {
		return spec.MustHave{
			Text: text, Quote: quote, Basis: spec.BasisChose,
			Alternatives: []spec.Alternative{
				{Label: "A cozy reading blog", Tradeoff: "easy to write, but readers only read"},
				{Label: "A recipe card library", Tradeoff: "readers can save recipes, but each recipe needs a photo"},
			},
		}
	}
	return spec.Change{
		ID: "bakery-blog", Title: "A blog for the bakery", Project: "Rosa's Bakery blog",
		Request: "I want a blog for my bakery", Why: "Customers can read news and recipes from the bakery.",
		MustHaves: spec.MustHaves{
			Goal:        spec.MustHave{Text: "A blog for the bakery", Quote: "I want a blog for my bakery", Basis: spec.BasisSaid},
			Users:       spec.MustHave{Text: "Customers who read; Rosa who writes", Quote: "customers read it and I write", Basis: spec.BasisSaid},
			CoreJourney: pick("Rosa writes a post and customers read it", "A cozy reading blog"),
			OutOfScope:  spec.MustHave{Text: "No shop and no payments", Quote: "no shop", Basis: spec.BasisSaid},
			Pages:       pick("Home with the newest posts; one page per post", "A cozy reading blog"),
			Look:        pick("Warm and calm: cream background, brown accent, 17 px serif body text", "A cozy reading blog"),
		},
		Outcomes: []spec.Outcome{{
			ID: "O1", Statement: "Customers see what is new at the bakery at once", Persona: "customer",
			Task: "opens the home page to read the newest post", Measure: "sees the newest post first within 2 seconds",
		}},
		Capabilities: []spec.Capability{{
			Name:  "posts",
			Story: "As a customer, I want to read the bakery's posts, so that I know what is new.",
			Requirements: []spec.Requirement{{
				ID: "BLOG-REQ-001", Title: "List posts", Priority: spec.Must, Source: spec.Said, Turn: 1, Serves: []string{"O1"},
				Text: "The blog SHALL list every published post, newest first.",
				Scenarios: []spec.Scenario{{
					ID: "BLOG-SC-001", Name: "Customer sees newest first",
					Given: []string{"3 posts published on 1, 2 and 3 May"},
					When:  []string{"a customer opens the home page"},
					Then:  []string{"the 3 May post is first", "the 1 May post is last"},
				}},
			}},
		}},
		Glossary: []spec.Term{{Term: "post", Meaning: "one article the bakery publishes"}},
		Design:   "Server-render pages; keep posts in a table.",
	}
}

func TestRequirementsTheDraftRuleExemptsAreNotCountedAsUntraced(t *testing.T) {
	c := weighedChange()
	c.Capabilities = append(c.Capabilities, spec.Capability{
		Name:  spec.QualityCapability,
		Story: "As a customer, I want pages to open quickly, so that I do not give up.",
		Requirements: []spec.Requirement{
			{ID: "QUAL-REQ-001", Title: "Fast pages", Priority: spec.Should, Source: spec.DecidedForYou, Text: "Pages SHALL open in at most 800 ms for 95% of visits."},
			{ID: "BLOG-REQ-009", Title: "Old archive", Priority: spec.Must, Source: spec.Said, Keeps: true, Text: "The archive SHALL keep its current URLs."},
		},
	})
	if m := Score(c); m.Traced.Of != 1 || m.Traced.Have != 1 {
		t.Fatalf("traced = %v, want 1/1: a quality or keeping requirement needs no outcome", m.Traced)
	}
}

func TestAWeighedChangeKeepsItsBasisAlternativesAndOutcomesThroughTheFilesItIsWrittenTo(t *testing.T) {
	repo := t.TempDir()
	c := weighedChange()
	if _, err := spec.Write(repo, c); err != nil {
		t.Fatal(err)
	}
	m, err := ScoreDir(filepath.Join(repo, "openspec", "changes", c.ID))
	if err != nil {
		t.Fatal(err)
	}
	if m.Legacy || m.Weighed.Have != 3 || m.Alts != 3 {
		t.Fatalf("basis did not survive the files: legacy=%v weighed=%v alternatives=%d detail=%+v", m.Legacy, m.Weighed, m.Alts, m.Detail)
	}
	if m.Outcomes != 1 || m.Measured.Have != 1 || m.Traced.Have != 1 || m.Untested != 0 {
		t.Fatalf("outcomes did not survive the files: outcomes=%d measured=%v traced=%v untested=%d", m.Outcomes, m.Measured, m.Traced, m.Untested)
	}
	if m.Vibe != 0 {
		t.Fatalf("a fully weighed, traced change fails %v", m.Failed)
	}
}
