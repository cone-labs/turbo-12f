package main

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/cone-labs/turbo-12f/internal/cloud/cloudstate"
	"github.com/cone-labs/turbo-12f/internal/cloud/ghapi"
	"github.com/cone-labs/turbo-12f/internal/connections"
	"github.com/cone-labs/turbo-12f/internal/db/schema"
	"github.com/cone-labs/turbo-12f/internal/jobfail"
	"github.com/cone-labs/turbo-12f/internal/metrics"
	"github.com/cone-labs/turbo-12f/internal/record"
	"github.com/cone-labs/turbo-12f/internal/rollup"
	"github.com/cone-labs/turbo-12f/internal/runner"
)

type workerConfig struct {
	Token       string
	GitHubAPI   string
	Person      string
	Environment string
	HomeDir     string
	State       cloudstate.Store
	T12Bin      string
	Action      cloudstate.Action
	RequestID   string
	Project     string
	Repository  string
	Acceptor    string
	SharedToken bool
	JobKey      string
	Args        map[string]string
	RunID       int64
	HTMLURL     string
	AskPass     string
	Progress    func(string)
	Creds       connections.Credentials
}

func main() {
	if err := runMain(); err != nil {
		fmt.Fprintln(os.Stderr, "t12-cloud-worker:", err)
		os.Exit(1)
	}
}

func loadConfig() (workerConfig, error) {
	homeDir := cmp.Or(strings.TrimSpace(os.Getenv("T12_HOME")), filepath.Join(os.TempDir(), "t12-worker-home"))
	absHome, err := filepath.Abs(homeDir)
	if err != nil {
		return workerConfig{}, err
	}
	t12Bin := cmp.Or(strings.TrimSpace(os.Getenv("T12_BIN")), "bin/t12")
	absBin, err := filepath.Abs(t12Bin)
	if err != nil {
		return workerConfig{}, err
	}
	args := map[string]string{}
	if raw := strings.TrimSpace(os.Getenv("T12_INPUT_ARGS_JSON")); raw != "" {
		if err := json.Unmarshal([]byte(raw), &args); err != nil {
			return workerConfig{}, fmt.Errorf("T12_INPUT_ARGS_JSON is not a JSON object of strings: %w", err)
		}
	}
	runID, _ := strconv.ParseInt(strings.TrimSpace(os.Getenv("GITHUB_RUN_ID")), 10, 64)
	htmlURL := ""
	if srv := strings.TrimSpace(os.Getenv("GITHUB_SERVER_URL")); srv != "" && os.Getenv("GITHUB_REPOSITORY") != "" && runID > 0 {
		htmlURL = fmt.Sprintf("%s/%s/actions/runs/%d", strings.TrimRight(srv, "/"), os.Getenv("GITHUB_REPOSITORY"), runID)
	}
	action := cloudstate.Action(strings.TrimSpace(os.Getenv("T12_INPUT_ACTION")))
	reqID := strings.TrimSpace(os.Getenv("T12_INPUT_REQUEST_ID"))
	jobKey := cmp.Or(strings.TrimSpace(os.Getenv("T12_INPUT_JOB_KEY")), reqID, "job-"+strconv.FormatInt(time.Now().Unix(), 10))
	return workerConfig{
		Environment: cmp.Or(strings.TrimSpace(os.Getenv("T12_ENV")), "production"),
		HomeDir:     absHome,
		T12Bin:      absBin,
		Action:      action,
		RequestID:   reqID,
		Project:     strings.TrimSpace(os.Getenv("T12_INPUT_PROJECT")),
		Repository:  strings.TrimSpace(os.Getenv("T12_INPUT_REPOSITORY")),
		Acceptor:    strings.TrimSpace(os.Getenv("T12_INPUT_ACCEPTOR")),
		JobKey:      jobKey,
		Args:        args,
		RunID:       runID,
		HTMLURL:     htmlURL,
	}, nil
}
func (c workerConfig) gh() *ghapi.Client {
	return &ghapi.Client{Token: c.Token, BaseURL: c.GitHubAPI}
}

func (c workerConfig) repoOwner(home record.Home) string {
	if events, err := home.Events(c.RequestID); err == nil {
		if owner := rollup.RepoOwner(events); owner != "" {
			return owner
		}
	}
	if c.SharedToken {
		return strings.TrimSpace(os.Getenv("T12_GITHUB_OWNER"))
	}
	return ""
}

func runMain() error {
	cfg, err := loadConfig()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	c, err := schema.Open(ctx)
	cancel()
	if err != nil {
		return fmt.Errorf("database: %w", err)
	}
	defer startDBMeter(c)()
	defer metrics.StartFromEnv()()
	if err := os.MkdirAll(cfg.HomeDir, 0o700); err != nil {
		return err
	}
	home, err := record.Open(c, cfg.HomeDir)
	if err != nil {
		return err
	}
	home = home.WithLogCache()
	cfg.State = cloudstate.Open(home)
	rec, err := cfg.startJobRecord()
	if err != nil {
		return err
	}
	_ = cfg.State.SaveJob(rec)

	tail := &rollingTail{}
	cfg.Progress = func(line string) {
		_, _ = fmt.Fprintln(io.MultiWriter(os.Stdout, tail), runner.Scrub(line))
	}
	cfg.Progress(jobfail.WorkerStartedPrefix + " " + cmp.Or(string(cfg.Action), "?") + " (run " + strconv.FormatInt(cfg.RunID, 10) + ")")
	rec.Lines = tail.snapshot()
	_ = cfg.State.SaveJob(rec)
	credErr := cfg.resolveCredentials(context.Background(), home, os.Stdout)
	if credErr == nil {
		cfg.Progress(jobfail.CredentialsReadyPrefix + cmp.Or(cfg.Person, "the factory"))
		askpass, cleanup, err := makeAskPass(cfg.Token)
		if err != nil {
			return err
		}
		defer cleanup()
		cfg.AskPass = askpass
	}
	job := &liveJob{rec: rec}
	stopTicker := make(chan struct{})
	var tickerWG sync.WaitGroup
	tickerWG.Go(func() {
		job.syncLinesEvery(stopTicker, jobLinesInterval, tail, cfg.State.SaveJob)
	})

	execErr := credErr
	if execErr == nil {
		execErr = executeAction(context.Background(), cfg, home, job, tail)
	}
	close(stopTicker)
	tickerWG.Wait()
	tail.finish()
	rec = job.rec

	finishRecord(&rec, tail.snapshot(), execErr)
	if serr := cfg.State.SaveJob(rec); serr != nil && (execErr == nil || jobfail.IsOutcome(execErr)) {
		return serr
	}
	if jobfail.IsOutcome(execErr) {
		cfg.Progress("The run ended as a factory outcome (a part blocked or waiting for a person). It is recorded on the conversation, so this job exits 0: " + execErr.Error())
		return nil
	}
	return execErr
}
