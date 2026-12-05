package engineer

import (
	"strings"
	"testing"

	"github.com/huyle-gradion/turbo-12f/assets"
)

func TestEngineerEscalateCategoryValidation(t *testing.T) {
	t.Run("explicit technical", func(t *testing.T) {
		r := &run{}
		sess := &sessionResult{}
		cb := r.onCall(sess)
		ok, msg, done := cb(ToolEscalate, map[string]any{
			"question":    "Which caching strategy?",
			"recommended": "In-memory LRU",
			"category":    "technical",
		})
		if !ok || !done || msg != "accepted" {
			t.Fatalf("got ok=%v done=%v msg=%q", ok, done, msg)
		}
		if sess.category != "technical" {
			t.Fatalf("sess.category = %q, want technical", sess.category)
		}
	})

	t.Run("explicit unrecoverable", func(t *testing.T) {
		r := &run{}
		sess := &sessionResult{}
		cb := r.onCall(sess)
		ok, msg, done := cb(ToolEscalate, map[string]any{
			"question": "Protected file conflict",
			"category": "unrecoverable",
		})
		if !ok || !done || msg != "accepted" {
			t.Fatalf("got ok=%v done=%v msg=%q", ok, done, msg)
		}
		if sess.category != "unrecoverable" {
			t.Fatalf("sess.category = %q, want unrecoverable", sess.category)
		}
	})

	t.Run("omitted category defaults to technical", func(t *testing.T) {
		r := &run{}
		sess := &sessionResult{}
		cb := r.onCall(sess)
		ok, _, done := cb(ToolEscalate, map[string]any{
			"question": "Which helper pattern?",
		})
		if !ok || !done {
			t.Fatalf("expected accepted, got ok=%v done=%v", ok, done)
		}
		if sess.category != "technical" {
			t.Fatalf("sess.category = %q, want technical", sess.category)
		}
	})

	t.Run("invalid category rejected", func(t *testing.T) {
		r := &run{}
		sess := &sessionResult{}
		cb := r.onCall(sess)
		ok, msg, done := cb(ToolEscalate, map[string]any{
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

func TestEngineerPromptForbidsMinorTechnicalEscalations(t *testing.T) {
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

func TestEngineerEscalateSchemaAllowsOmittedCategory(t *testing.T) {
	req, _ := escalateArgs()["required"].([]string)
	for _, r := range req {
		if r == "category" {
			t.Fatalf("escalateArgs().required must not include category so omitted category can default to technical: %v", req)
		}
	}
}
