package ui

import (
	"slices"
	"testing"
)

func TestAutoResolveUIPlumbing(t *testing.T) {
	if !slices.Contains(plainKeys, "autonomy.auto_resolve_technical") {
		t.Fatalf("plainKeys missing autonomy.auto_resolve_technical")
	}
	if v := parseOptionalBool(""); v != nil {
		t.Fatalf("empty string should parse to nil, got %v", *v)
	}
	if v := parseOptionalBool("true"); v == nil || !*v {
		t.Fatalf("true should parse to &true, got %v", v)
	}
	if v := parseOptionalBool("false"); v == nil || *v {
		t.Fatalf("false should parse to &false, got %v", v)
	}
}
