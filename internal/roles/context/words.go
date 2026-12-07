package rolecontext

import (
	"fmt"
	"strings"

	"github.com/huyle-gradion/turbo-12f/internal/record"
)

func PersonWords(events []record.Event) string {
	var b strings.Builder
	for _, e := range events {
		if e.Type != record.EvInput {
			continue
		}
		text, _ := e.Detail["text"].(string)
		text = strings.TrimSpace(text)
		if text == "" {
			continue
		}
		if b.Len() == 0 {
			b.WriteString("## What the person said, word for word\n\nThe requirements were written from these words. Where a requirement words a behaviour more loosely than the person did, build and check the behaviour the person described.\n")
		}
		fmt.Fprintf(&b, "\n%s\n", quote(text))
	}
	return b.String()
}

func quote(s string) string {
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		lines[i] = "> " + l
	}
	return strings.Join(lines, "\n")
}
