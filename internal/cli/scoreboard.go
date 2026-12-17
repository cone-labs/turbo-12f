package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/cone-labs/turbo-12f/internal/db/schema"
	"github.com/cone-labs/turbo-12f/internal/record"
	rolecontext "github.com/cone-labs/turbo-12f/internal/roles/context"
	"github.com/cone-labs/turbo-12f/internal/scoreboard"
)

func init() {
	commands["scoreboard"] = command{
		"score CHANGE_DIR... [--json] | compare DIR_A DIR_B [--json] | diversity CHANGE_DIR... [--json] | briefs [--json] | " +
			"export --home DIR --conversation ID --out DIR | run BRIEF_ID... [--harness H] [--model M] [--work DIR] [--t12 PATH] [--json]  (CHANGE_DIR is openspec/changes/<id>)",
		cmdScoreboard,
	}
	noDatabase["scoreboard"] = true
}

func cmdScoreboard(e env, set *flag.FlagSet, args []string) error {
	if len(args) == 0 {
		set.Usage()
		return errUsage
	}
	sub := flag.NewFlagSet("t12 scoreboard "+args[0], flag.ContinueOnError)
	sub.SetOutput(e.stderr)
	sub.Usage = func() { set.Usage() }
	asJSON := sub.Bool("json", false, "print JSON")
	switch args[0] {
	case "score":
		pos, err := parseInterspersed(sub, args[1:])
		if err != nil {
			return err
		}
		if len(pos) == 0 {
			return usageError(sub, "name at least one change directory")
		}
		ms, err := scoreAll(pos)
		if err != nil {
			return err
		}
		if *asJSON {
			return writeJSON(e, ms)
		}
		fmt.Fprint(e.stdout, scoreboard.Table(ms))
		return nil
	case "compare":
		pos, err := parseInterspersed(sub, args[1:])
		if err != nil {
			return err
		}
		if len(pos) != 2 {
			return usageError(sub, "compare takes exactly two change directories")
		}
		ms, err := scoreAll(pos)
		if err != nil {
			return err
		}
		if ms[0].Label == ms[1].Label {
			ms[0].Label, ms[1].Label = pos[0], pos[1]
		}
		if *asJSON {
			return writeJSON(e, ms)
		}
		fmt.Fprint(e.stdout, scoreboard.Compare(ms[0], ms[1]))
		return nil
	case "diversity":
		pos, err := parseInterspersed(sub, args[1:])
		if err != nil {
			return err
		}
		if len(pos) < 2 {
			return usageError(sub, "diversity compares at least two change directories")
		}
		d, err := scoreboard.DiverseDirs(pos)
		if err != nil {
			return err
		}
		if *asJSON {
			return writeJSON(e, d)
		}
		fmt.Fprint(e.stdout, d.String())
		return nil
	case "briefs":
		if _, err := parseInterspersed(sub, args[1:]); err != nil {
			return err
		}
		bs, err := scoreboard.Briefs()
		if err != nil {
			return err
		}
		if *asJSON {
			return writeJSON(e, bs)
		}
		for _, b := range bs {
			fmt.Fprintf(e.stdout, "%-20s %-9s %s\n", b.ID, b.Mode, b.Kind)
		}
		return nil
	case "run":
		return cmdScoreboardRun(e, sub, asJSON, args[1:])
	case "export":
		return cmdScoreboardExport(e, sub, args[1:])
	}
	set.Usage()
	return errUsage
}

func parseInterspersed(set *flag.FlagSet, args []string) ([]string, error) {
	var pos []string
	for {
		if err := set.Parse(args); err != nil {
			return nil, errUsage
		}
		if set.NArg() == 0 {
			return pos, nil
		}
		pos = append(pos, set.Arg(0))
		args = set.Args()[1:]
	}
}

func scoreAll(dirs []string) ([]scoreboard.Metrics, error) {
	var ms []scoreboard.Metrics
	for _, dir := range dirs {
		m, err := scoreboard.ScoreDir(dir)
		if err != nil {
			return nil, err
		}
		ms = append(ms, m)
	}
	return ms, nil
}

type scoreboardRun struct {
	scoreboard.Run
	Metrics *scoreboard.Metrics `json:"metrics,omitempty"`
	Error   string              `json:"error,omitempty"`
}

func cmdScoreboardRun(e env, sub *flag.FlagSet, asJSON *bool, args []string) error {
	harness := sub.String("harness", "", "model harness for the context creator (T12_HARNESS)")
	model := sub.String("model", "", "model for the context creator (T12_MODEL)")
	work := sub.String("work", "", "directory for the fresh homes and the resulting changes (default: a new temporary directory)")
	bin := sub.String("t12", "", "t12 binary that runs the intake (default: this one)")
	pos, err := parseInterspersed(sub, args)
	if err != nil {
		return err
	}
	if len(pos) == 0 {
		return usageError(sub, "name at least one brief id (t12 scoreboard briefs lists them)")
	}
	briefs, err := scoreboard.Briefs()
	if err != nil {
		return err
	}
	var chosen []scoreboard.Brief
	for _, id := range pos {
		b, err := scoreboard.FindBrief(briefs, id)
		if err != nil {
			return err
		}
		chosen = append(chosen, b)
	}
	if *bin == "" {
		if *bin, err = os.Executable(); err != nil {
			return err
		}
	}
	if *work == "" {
		if *work, err = os.MkdirTemp("", "t12-scoreboard-"); err != nil {
			return err
		}
	}
	var env []string
	if *harness != "" {
		env = append(env, "T12_HARNESS="+*harness)
	}
	if *model != "" {
		env = append(env, "T12_MODEL="+*model)
	}
	drv := scoreboard.Driver{T12: scoreboard.ExecTool{Bin: *bin, Env: env}, WorkDir: *work}
	var runs []scoreboardRun
	var failed []string
	for _, b := range chosen {
		r, derr := drv.Drive(b)
		out := scoreboardRun{Run: r}
		if derr == nil {
			var m scoreboard.Metrics
			if m, derr = scoreboard.ScoreDir(r.Dir); derr == nil {
				m.Label = b.ID
				out.Metrics = &m
			}
		}
		if derr != nil {
			out.Error = derr.Error()
			failed = append(failed, b.ID)
		}
		runs = append(runs, out)
	}
	if *asJSON {
		if err := writeJSON(e, runs); err != nil {
			return err
		}
	} else {
		var ms []scoreboard.Metrics
		for _, r := range runs {
			if r.Metrics != nil {
				ms = append(ms, *r.Metrics)
			}
			if r.Error != "" {
				fmt.Fprintf(e.stderr, "brief %s: %s\n", r.Brief, r.Error)
			} else if !r.Ready {
				fmt.Fprintf(e.stderr, "brief %s: intake was not ready after %d turns; scored the draft as it stood\n", r.Brief, r.Turns)
			}
		}
		if len(ms) > 0 {
			fmt.Fprint(e.stdout, scoreboard.Table(ms))
		}
		fmt.Fprintf(e.stdout, "\nchanges are under %s\n", *work)
	}
	if len(failed) > 0 {
		return fmt.Errorf("%d brief(s) did not complete: %s", len(failed), strings.Join(failed, ", "))
	}
	return nil
}

func cmdScoreboardExport(e env, sub *flag.FlagSet, args []string) error {
	home := sub.String("home", "", "state home")
	req := conversationFlag(sub, "conversation whose draft to write out")
	out := sub.String("out", "", "directory to write the change files into")
	if _, err := parseInterspersed(sub, args); err != nil {
		return err
	}
	if *req == "" || *out == "" {
		return usageError(sub, "export needs --conversation and --out")
	}
	if e.DB == nil {
		c, err := schema.Open(context.Background())
		if err != nil {
			return err
		}
		e.DB = c
	}
	h, err := e.openHome(*home)
	if err != nil {
		return err
	}
	scope := record.RequestScope(*req)
	files, err := h.ListFiles(scope, rolecontext.DraftPrefix)
	if err != nil {
		return err
	}
	if len(files) == 0 {
		return errors.New("conversation " + *req + " has no draft yet")
	}
	prefix := rolecontext.DraftPrefix + "/"
	for _, f := range files {
		data, err := h.ReadFile(scope, f)
		if err != nil {
			return err
		}
		dest := filepath.Join(*out, filepath.FromSlash(strings.TrimPrefix(f, prefix)))
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(dest, data, 0o644); err != nil {
			return err
		}
	}
	fmt.Fprintf(e.stdout, "wrote %d file(s) to %s\n", len(files), *out)
	return nil
}
