package ui

import (
	"testing"

	"github.com/cone-labs/turbo-12f/internal/board"
	"github.com/cone-labs/turbo-12f/internal/cloud/kanban"
)

func TestBoardAndFactoryAgreeOnTheirLabels(t *testing.T) {
	if board.LabelFactory != kanban.LabelFactory || board.LabelReady != kanban.LabelReady {
		t.Fatalf("board %q/%q, factory %q/%q", board.LabelFactory, board.LabelReady, kanban.LabelFactory, kanban.LabelReady)
	}
}
