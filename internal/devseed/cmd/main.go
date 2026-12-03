package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/huyle-gradion/turbo-12f/internal/access"
	"github.com/huyle-gradion/turbo-12f/internal/db"
	"github.com/huyle-gradion/turbo-12f/internal/db/schema"
	"github.com/huyle-gradion/turbo-12f/internal/devseed"
	"github.com/huyle-gradion/turbo-12f/internal/feedbackdb"
	"github.com/huyle-gradion/turbo-12f/internal/record"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "t12-devseed: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	homeFlag := flag.String("home", "", "local dev state home (default $T12_HOME)")
	loginURL := flag.String("login-url", "", "optional base URL to mint a one-click operator sign-in link")
	flag.Parse()

	if err := devseed.CheckLocalEnv(os.Getenv); err != nil {
		return err
	}

	homeDir, err := record.ResolveHome(*homeFlag)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	endpoint, err := db.EndpointFromEnv()
	if err != nil {
		return err
	}
	client, err := db.New(db.Config{
		URL:      os.Getenv(db.EnvURL),
		Endpoint: endpoint,
		Objects:  nil,
	})
	if err != nil {
		return err
	}
	if _, err := schema.Migrate(ctx, client); err != nil {
		return err
	}

	h, err := record.Open(client, homeDir)
	if err != nil {
		return err
	}
	acc := access.Open(client)
	fb := feedbackdb.New(client, nil)

	res, err := devseed.Seed(ctx, devseed.Config{
		Home:     h,
		Access:   acc,
		Feedback: fb,
		Now:      time.Now().UTC(),
	})
	if err != nil {
		return err
	}
	if res.AlreadySeeded {
		fmt.Println("devseed: already seeded (kept existing data; run scripts/dev.sh --reset to re-seed fresh)")
	} else {
		fmt.Printf("devseed: seeded %d users, %d teams, %d projects, %d conversations, %d board issues, %d env vars, %d feedback reports\n",
			res.Users, res.Teams, res.Projects, res.Conversations, res.BoardIssues, res.EnvVars, res.FeedbackItems)
	}
	if *loginURL != "" {
		link, err := devseed.MintDevLoginLink(acc, *loginURL)
		if err != nil {
			return err
		}
		fmt.Printf("login_url=%s\n", link)
	}
	return nil
}
