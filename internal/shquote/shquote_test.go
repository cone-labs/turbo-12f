package shquote

import "testing"

func TestQuoteAndJoinMatchPython(t *testing.T) {
	cases := map[string]string{"": "''", "abc": "abc", "a-b_c/d.e:f=g,h@i%j+k": "a-b_c/d.e:f=g,h@i%j+k",
		"a b": "'a b'", "it's": `'it'"'"'s'`, "$x": "'$x'", "é": "'é'"}
	for in, want := range cases {
		if got := Quote(in); got != want {
			t.Errorf("Quote(%q) = %q, want %q", in, got, want)
		}
	}
	if got := Join([]string{"git", "push", "origin", "task/x y"}); got != "git push origin 'task/x y'" {
		t.Errorf("Join = %q", got)
	}
}
