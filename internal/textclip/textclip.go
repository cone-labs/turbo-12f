package textclip

import (
	"strings"
	"unicode/utf8"
)

func Clip(s string, maxRunes int, ellipsis string) string {
	if len(s) <= maxRunes {
		return s
	}
	n := 0
	for i := range s {
		if n >= maxRunes {
			return s[:i] + ellipsis
		}
		n++
	}
	return s
}

func ClipBytes(s string, maxBytes int, ellipsis string) string {
	if len(s) <= maxBytes {
		return s
	}
	cut := max(maxBytes, 0)
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return s[:cut] + ellipsis
}

func Fit(s string, maxRunes int, ellipsis string) string {
	return fit(s, maxRunes, ellipsis, false)
}

func FitLine(s string, maxRunes int, ellipsis string) string {
	return fit(strings.Join(strings.Fields(s), " "), maxRunes, ellipsis, true)
}

func fit(s string, maxRunes int, ellipsis string, trim bool) string {
	if len(s) <= maxRunes || utf8.RuneCountInString(s) <= maxRunes {
		return s
	}
	room := maxRunes - utf8.RuneCountInString(ellipsis)
	if room <= 0 {
		return Clip(s, maxRunes, "")
	}
	head := Clip(s, room, "")
	if trim {
		head = strings.TrimRight(head, " ")
	}
	return head + ellipsis
}
