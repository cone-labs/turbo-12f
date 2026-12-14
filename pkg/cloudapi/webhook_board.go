package cloudapi

import (
	"context"
	"net/http"
	"time"

	"github.com/cone-labs/turbo-12f/internal/board"
)

// The GitHub App (or the repository webhook) must subscribe to board.WebhookEvents and hold Issues, Pull requests and Checks read.

func (c *cloudRuntime) boardWebhook(ctx context.Context, w http.ResponseWriter, event string, body []byte) bool {
	if !board.HandlesEvent(event) {
		return false
	}
	ctx, cancel := context.WithTimeout(ctx, 50*time.Second)
	defer cancel()
	res, err := c.server.BoardEvent(ctx, event, body)
	if event == "issue_comment" {
		return false
	}
	if err != nil {
		writeConfigError(w, http.StatusInternalServerError, "board: "+err.Error())
		return true
	}
	resp := map[string]any{"board": true, "imported": res.Imported, "updated": res.Updated, "moved": res.Moved, "conflicts": res.Conflicts}
	if res.Ignored != "" {
		resp["ignored"] = res.Ignored
	}
	if len(res.Notes) > 0 {
		resp["notes"] = res.Notes
	}
	if len(res.Warnings) > 0 {
		resp["warnings"] = res.Warnings
	}
	writeJSONResponse(w, http.StatusOK, resp)
	return true
}
