package analyzer

import (
	"strings"
	"testing"

	"github.com/huyle-gradion/turbo-12f/assets"
)

func TestEscalateCategoryValidation(t *testing.T) {
	t.Run("explicit technical", func(t *testing.T) {
		r := &run{}
		ok, msg, done := r.onCall(ToolEscalate, map[string]any{
			"question":    "Should we use polling or SSE?",
			"recommended": "Use SSE",
			"category":    "technical",
		})
		if !ok || !done || msg != "accepted" {
			t.Fatalf("got ok=%v done=%v msg=%q", ok, done, msg)
		}
		if r.escalCategory != "technical" {
			t.Fatalf("escalCategory = %q, want technical", r.escalCategory)
		}
	})

	t.Run("explicit unrecoverable", func(t *testing.T) {
		r := &run{}
		ok, msg, done := r.onCall(ToolEscalate, map[string]any{
			"question": "Missing Stripe secret key",
			"category": "unrecoverable",
		})
		if !ok || !done || msg != "accepted" {
			t.Fatalf("got ok=%v done=%v msg=%q", ok, done, msg)
		}
		if r.escalCategory != "unrecoverable" {
			t.Fatalf("escalCategory = %q, want unrecoverable", r.escalCategory)
		}
	})

	t.Run("omitted category defaults to technical", func(t *testing.T) {
		r := &run{}
		ok, _, done := r.onCall(ToolEscalate, map[string]any{
			"question": "Which module layout?",
		})
		if !ok || !done {
			t.Fatalf("expected accepted, got ok=%v done=%v", ok, done)
		}
		if r.escalCategory != "technical" {
			t.Fatalf("escalCategory = %q, want technical", r.escalCategory)
		}
	})

	t.Run("invalid category rejected", func(t *testing.T) {
		r := &run{}
		ok, msg, done := r.onCall(ToolEscalate, map[string]any{
			"question": "Which option?",
			"category": "maybe",
		})
		if ok || done {
			t.Fatalf("expected rejection, got ok=%v done=%v", ok, done)
		}
		if !strings.Contains(msg, "technical") || !strings.Contains(msg, "unrecoverable") {
			t.Fatalf("unexpected rejection message: %q", msg)
		}
	})
}

func TestAnalyzerPromptForbidsMinorTechnicalEscalations(t *testing.T) {
	raw, err := assets.Files.ReadFile(PromptFile)
	if err != nil {
		t.Fatalf("read %s: %v", PromptFile, err)
	}
	text := strings.ToLower(string(raw))
	for _, want := range []string{"category", "technical", "unrecoverable", "typecheck"} {
		if !strings.Contains(text, want) {
			t.Errorf("%s missing %q", PromptFile, want)
		}
	}
}

func TestEscalateSchemaAllowsOmittedCategory(t *testing.T) {
	req, _ := escalateArgs()["required"].([]string)
	for _, r := range req {
		if r == "category" {
			t.Fatalf("escalateArgs().required must not include category so omitted category can default to technical: %v", req)
		}
	}
}
