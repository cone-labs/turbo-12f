package scoreboard

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type Tool interface {
	Run(args ...string) ([]byte, error)
}

type ExecTool struct {
	Bin  string
	Args []string
	Env  []string
}

func (t ExecTool) Run(args ...string) ([]byte, error) {
	cmd := exec.Command(t.Bin, append(append([]string{}, t.Args...), args...)...)
	cmd.Env = append(os.Environ(), t.Env...)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Run(); err != nil {
		return out.Bytes(), fmt.Errorf("t12 %s: %w: %s", strings.Join(args[:min(len(args), 2)], " "), err, strings.TrimSpace(errb.String()+" "+out.String()))
	}
	return out.Bytes(), nil
}

type Given struct {
	Turn     int    `json:"turn"`
	MustHave string `json:"must_have"`
	Question string `json:"question"`
	Kind     string `json:"kind"`
	Answer   string `json:"answer"`
}

type Run struct {
	Brief        string  `json:"brief"`
	Conversation string  `json:"conversation"`
	ChangeID     string  `json:"change_id"`
	Dir          string  `json:"dir"`
	Turns        int     `json:"turns"`
	Ready        bool    `json:"ready"`
	Given        []Given `json:"given"`
}

type Driver struct {
	T12      Tool
	WorkDir  string
	MaxTurns int
}

const DefaultMaxTurns = 12

type askReply struct {
	Request   string     `json:"request"`
	Ready     bool       `json:"ready"`
	Questions []Question `json:"questions"`
	ChangeID  string     `json:"change_id"`
	Error     string     `json:"error"`
}

func (d Driver) ask(args ...string) (askReply, error) {
	out, err := d.T12.Run(append([]string{"ask"}, args...)...)
	if err != nil {
		return askReply{}, err
	}
	var r askReply
	if err := json.Unmarshal(out, &r); err != nil {
		return askReply{}, fmt.Errorf("t12 ask printed no JSON: %w: %.200s", err, out)
	}
	if r.Error != "" {
		return askReply{}, errors.New(r.Error)
	}
	return r, nil
}

func (d Driver) Drive(b Brief) (Run, error) {
	run := Run{Brief: b.ID}
	if err := b.Validate(); err != nil {
		return run, err
	}
	maxTurns := d.MaxTurns
	if maxTurns <= 0 {
		maxTurns = DefaultMaxTurns
	}
	root := filepath.Join(d.WorkDir, b.ID)
	home := filepath.Join(root, "home")
	if err := os.MkdirAll(home, 0o755); err != nil {
		return run, err
	}
	out, err := d.T12.Run("repo", "init", "--home", home, "--name", b.ID, "--json")
	if err != nil {
		return run, err
	}
	var repo struct {
		RepoDir string `json:"project_dir"`
	}
	if err := json.Unmarshal(out, &repo); err != nil || repo.RepoDir == "" {
		return run, fmt.Errorf("t12 repo init printed no project_dir: %.200s", out)
	}

	reply, err := d.ask("--home", home, "--project-dir", repo.RepoDir, "--mode", b.Mode, "--json", b.Request)
	if err != nil {
		return run, err
	}
	run.Conversation, run.Turns = reply.Request, 1
	for !reply.Ready {
		if run.Turns >= maxTurns {
			break
		}
		if len(reply.Questions) == 0 {
			return run, fmt.Errorf("brief %s: turn %d is not ready and asks nothing, so the persona has nothing to answer", b.ID, run.Turns)
		}
		answers := make([]string, len(reply.Questions))
		for i, q := range reply.Questions {
			a := b.AnswerFor(q.MustHave)
			if answers[i], err = a.Resolve(q); err != nil {
				return run, fmt.Errorf("brief %s: %w", b.ID, err)
			}
			run.Given = append(run.Given, Given{Turn: run.Turns, MustHave: q.MustHave, Question: q.Text, Kind: string(a.Kind), Answer: answers[i]})
		}
		reply, err = d.ask("--home", home, "--conversation", run.Conversation, "--json", "--answer", BatchAnswer(reply.Questions, answers))
		if err != nil {
			return run, err
		}
		run.Turns++
	}
	run.Ready = reply.Ready
	run.ChangeID = reply.ChangeID
	if run.ChangeID == "" {
		return run, fmt.Errorf("brief %s: t12 ask named no change after %d turn(s)", b.ID, run.Turns)
	}
	run.Dir = filepath.Join(root, "openspec", "changes", run.ChangeID)
	if _, err := d.T12.Run("scoreboard", "export", "--home", home, "--conversation", run.Conversation, "--out", run.Dir); err != nil {
		return run, err
	}
	return run, nil
}
