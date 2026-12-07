package rolecontext_test

import (
	"strings"
	"testing"

	"github.com/huyle-gradion/turbo-12f/internal/record"
	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

func TestPersonWordsQuoteEveryTurnOfThePersonInOrder(t *testing.T) {
	events := []record.Event{
		{Type: record.EvInput, Detail: map[string]any{"text": "A daily to-do app.\nIt pays coins."}},
		{Type: record.EvQuestion, Detail: map[string]any{"text": "Which platform?"}},
		{Type: record.EvInput, Detail: map[string]any{"text": "  "}},
		{Type: record.EvInput, Detail: map[string]any{"text": "The field stops accepting more after 80 characters."}},
	}
	got := rolecontext.PersonWords(events)
	first := strings.Index(got, "> A daily to-do app.\n> It pays coins.")
	second := strings.Index(got, "> The field stops accepting more after 80 characters.")
	if first < 0 || second < first {
		t.Fatalf("both turns must be quoted in order:\n%s", got)
	}
	if strings.Contains(got, "Which platform") {
		t.Fatalf("the factory's own question is not the person's words:\n%s", got)
	}
}

func TestPersonWordsAreEmptyWhenThePersonSaidNothing(t *testing.T) {
	if got := rolecontext.PersonWords([]record.Event{{Type: record.EvQuestion}}); got != "" {
		t.Fatalf("got %q", got)
	}
}
