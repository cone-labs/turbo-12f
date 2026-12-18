package main

import (
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/cone-labs/turbo-12f/internal/cloud/cloudstate"
	"github.com/cone-labs/turbo-12f/internal/jobfail"
)

const jobLinesInterval = 3 * time.Second

func (cfg workerConfig) startJobRecord() (cloudstate.JobRecord, error) {
	rec, ok, err := cfg.State.LoadJob(cfg.JobKey)
	if err != nil {
		return cloudstate.JobRecord{}, fmt.Errorf("loading job %s: %w", cfg.JobKey, err)
	}
	if !ok {
		rec = cloudstate.JobRecord{
			Key:        cfg.JobKey,
			RequestID:  cfg.RequestID,
			Action:     string(cfg.Action),
			Project:    cfg.Project,
			Repository: cfg.Repository,
			Actor:      cfg.Acceptor,
			StartedAt:  time.Now().Unix(),
		}
	}
	rec.Status = "in_progress"
	if cfg.RunID > 0 {
		rec.RunID = cfg.RunID
	}
	if cfg.HTMLURL != "" {
		rec.HTMLURL = cfg.HTMLURL
	}
	return rec, nil
}

type liveJob struct {
	mu  sync.Mutex
	rec cloudstate.JobRecord
}

func (j *liveJob) setAction(action cloudstate.Action) {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.rec.Action = string(action)
}

func finishRecord(rec *cloudstate.JobRecord, lines []string, err error) {
	rec.Lines = lines
	rec.EndedAt = time.Now().Unix()
	rec.Status = "completed"
	if err != nil && !jobfail.IsOutcome(err) {
		rec.Conclusion, rec.Error = "failure", jobfail.FailureMessage("", lines, err)
		return
	}
	rec.Conclusion, rec.Error = "success", ""
}

func (j *liveJob) syncLines(tail *rollingTail, save func(cloudstate.JobRecord) error) {
	lines := tail.snapshot()
	j.mu.Lock()
	defer j.mu.Unlock()
	if slices.Equal(lines, j.rec.Lines) {
		return
	}
	j.rec.Lines = lines
	_ = save(j.rec)
}

func (j *liveJob) syncLinesEvery(stop <-chan struct{}, every time.Duration, tail *rollingTail, save func(cloudstate.JobRecord) error) {
	tk := time.NewTicker(every)
	defer tk.Stop()
	for {
		select {
		case <-stop:
			return
		case <-tk.C:
			j.syncLines(tail, save)
		}
	}
}
