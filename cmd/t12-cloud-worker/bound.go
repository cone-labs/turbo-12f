package main

import (
	"path/filepath"

	"github.com/cone-labs/turbo-12f/internal/record"
)

func resolveFromBound(home record.Home, reqID, prodName, repoSlug string) (string, string, string) {
	evs, err := home.Events(reqID)
	if err != nil {
		return record.ProjectDir(home.Dir, prodName), prodName, repoSlug
	}
	var boundRepo, boundGH string
	for _, ev := range evs {
		if ev.Type == record.EvProjectBound {
			boundRepo, _ = ev.Detail["repo"].(string)
			boundGH, _ = ev.Detail["github"].(string)
		}
	}
	if prodName == "" && boundRepo != "" {
		prodName = filepath.Base(boundRepo)
	}
	if repoSlug == "" {
		repoSlug = boundGH
	}
	if prodName != "" {
		return record.ProjectDir(home.Dir, prodName), prodName, repoSlug
	}
	return boundRepo, prodName, repoSlug
}
