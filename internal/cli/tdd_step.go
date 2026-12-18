package cli

import (
	"context"
	"flag"
	"fmt"

	"github.com/cone-labs/turbo-12f/internal/model"
	"github.com/cone-labs/turbo-12f/internal/tdd"
)

func cmdTddStep(e env, set *flag.FlagSet, args []string) error {
	unit := set.String("unit", "", "integrate this lane")
	home, taskID, err := runFlags(e, set, args)
	if err != nil {
		return err
	}
	if *unit != "" {
		return withLaneActivity(home, taskID, *unit, func(ctx context.Context) error {
			return integrateLane(ctx, e, home, taskID, *unit)
		})
	}
	return withRunActivity(home, taskID, func(ctx context.Context) error {
		run, err := model.LoadRun(home, taskID)
		if err != nil {
			return err
		}
		if err := model.CheckBudgets(run); err != nil {
			return err
		}
		if err := requireProbes(run); err != nil {
			return err
		}
		if err := checkWorktree(e, run); err != nil {
			return err
		}
		engine := tdd.Engine{Ctx: ctx, Home: home, Run: run, Host: stepHost{env: e, home: home, run: run}, Repo: e.Trees(model.Str(run["worktree"]))}
		message, err := engine.Final()
		if err != nil {
			return err
		}
		fmt.Fprintln(e.stdout, message)
		return nil
	})
}
