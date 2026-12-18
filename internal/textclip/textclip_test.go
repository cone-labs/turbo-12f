package textclip

import (
	"testing"
	"unicode/utf8"
)

func TestClip(t *testing.T) {
	for _, tc := range []struct {
		name, in string
		max      int
		ellipsis string
		want     string
	}{
		{"short", "abc", 5, "…", "abc"},
		{"exact", "abcde", 5, "…", "abcde"},
		{"cut", "abcdef", 5, "…", "abcde…"},
		{"cut without ellipsis", "abcdef", 3, "", "abc"},
		{"multibyte within limit", "héllo", 5, "…", "héllo"},
		{"multibyte cut counts runes", "héllo wörld", 6, "...", "héllo ..."},
		{"cjk", "日本語のテキスト", 3, "…", "日本語…"},
		{"zero", "abc", 0, "", ""},
		{"negative", "abc", -1, "", ""},
		{"empty", "", 0, "…", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := Clip(tc.in, tc.max, tc.ellipsis); got != tc.want {
				t.Errorf("Clip(%q, %d, %q) = %q, want %q", tc.in, tc.max, tc.ellipsis, got, tc.want)
			}
		})
	}
}

func TestClipBytesNeverSplitsARune(t *testing.T) {
	for _, tc := range []struct {
		name, in string
		max      int
		ellipsis string
		want     string
	}{
		{"short", "abc", 5, "…", "abc"},
		{"ascii cut", "abcdef", 3, "…", "abc…"},
		{"cut inside a 2-byte rune backs up", "aébc", 2, "", "a"},
		{"cut inside a 3-byte rune backs up", "a日本", 3, "…", "a…"},
		{"cut on a boundary", "a日本", 4, "", "a日"},
		{"first rune does not fit", "日本", 2, "", ""},
		{"zero", "abc", 0, "", ""},
		{"negative", "abc", -1, "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := ClipBytes(tc.in, tc.max, tc.ellipsis)
			if got != tc.want {
				t.Errorf("ClipBytes(%q, %d, %q) = %q, want %q", tc.in, tc.max, tc.ellipsis, got, tc.want)
			}
			if !utf8.ValidString(got) {
				t.Errorf("ClipBytes(%q, %d) = %q is not valid UTF-8", tc.in, tc.max, got)
			}
		})
	}
}

func TestFit(t *testing.T) {
	for _, tc := range []struct {
		name, in string
		max      int
		ellipsis string
		want     string
	}{
		{"short", "abc", 5, "…", "abc"},
		{"exact", "abcde", 5, "…", "abcde"},
		{"ellipsis counts toward the limit", "abcdef", 5, "…", "abcd…"},
		{"three dots", "abcdefgh", 6, "...", "abc..."},
		{"multibyte fits by runes not bytes", "日本語", 3, "…", "日本語"},
		{"multibyte cut", "日本語のテキスト", 4, "…", "日本語…"},
		{"limit no larger than the ellipsis drops it", "abcdef", 3, "...", "abc"},
		{"limit of one", "abcdef", 1, "…", "a"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := Fit(tc.in, tc.max, tc.ellipsis); got != tc.want {
				t.Errorf("Fit(%q, %d, %q) = %q, want %q", tc.in, tc.max, tc.ellipsis, got, tc.want)
			}
		})
	}
}

func TestFitLine(t *testing.T) {
	for _, tc := range []struct {
		name, in string
		max      int
		want     string
	}{
		{"collapses whitespace", "  a \n\t b   c ", 10, "a b c"},
		{"cut drops a dangling space", "hello world again", 7, "hello…"},
		{"cut mid-word", "hello world", 8, "hello w…"},
		{"multibyte", "héllo   wörld", 8, "héllo w…"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := FitLine(tc.in, tc.max, "…"); got != tc.want {
				t.Errorf("FitLine(%q, %d) = %q, want %q", tc.in, tc.max, got, tc.want)
			}
		})
	}
}
