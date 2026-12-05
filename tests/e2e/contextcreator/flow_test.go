package contextcreator

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/huyle-gradion/turbo-12f/internal/model"
)

func TestARequestGoesFromStartToArchiveAndItsTaskFilesArePrepared(t *testing.T) {
	t.Parallel()
	p := newProject(t, "CCFAKE_BAD_FIRST=1", "CCFAKE_DISAGREE_ONCE=1")
	write(t, filepath.Join(p.Root, "notes.md"), "# Notes\nreps work on phones and laptops\n")

	r := p.cc("", "start", "--repo", p.Repo, "--project", "chatbridge", "--request", "Reps want to untick chats, so they stop reaching the CRM",
		"--file", filepath.Join(p.Root, "notes.md"), "--max-turns", "12")
	id := p.conversation()
	if !strings.HasPrefix(id, "cc-") || !strings.HasSuffix(id, "-reps-want-to-untick-chats-so-they-stop") {
		t.Errorf("conversation id %q", id)
	}
	if !strings.Contains(r.Stdout, "conversation "+id) || !strings.Contains(r.Stdout, "Thanks, I read your request") ||
		!strings.Contains(r.Stdout, "[turn 1 of 12, capture;") {
		t.Errorf("start printed:\n%s", r.Stdout)
	}

	reply := func(text string) result {
		return p.cc("", "reply", "--id", id, "--text", text)
	}
	if r := reply("Yes, and they should work offline."); !strings.Contains(r.Stdout, "So unticking a chat stops its new messages. Right?") {
		t.Errorf("mirror:\n%s", r.Stdout)
	}
	if r := p.cc("Right.\n", "reply", "--id", id); !strings.Contains(r.Stdout, "should messages that are already waiting be dropped?") {
		t.Errorf("ask:\n%s", r.Stdout)
	}
	if r := reply("Yes, drop them."); !strings.Contains(r.Stdout, "Shall I hand this over to be built?") {
		t.Errorf("confirm:\n%s", r.Stdout)
	}

	r = reply("Yes, hand it over.")
	for _, want := range []string{"Gate 4: the builders disagree on 1 of 2 requirements", `R2 (specs/outbox/spec.md, "Dropped messages are counted")`,
		"One thing is still unclear", "[turn 6 of 12, ask;"} {
		if !strings.Contains(r.Stdout, want) {
			t.Errorf("send-back output lacks %q:\n%s", want, r.Stdout)
		}
	}
	if strings.Contains(r.Stdout, "Ready:") {
		t.Errorf("a draft the builders disagree on is ready:\n%s", r.Stdout)
	}
	st := p.state(id)
	if st["status"] != "drafting" || st["paused_for"] != "person-reply" || len(st["builder_gaps"].([]any)) != 1 {
		t.Fatalf("state after the send-back: %v", st)
	}

	if r := reply("Exactly 3 messages."); !strings.Contains(r.Stdout, "Shall I hand this over to be built?") || strings.Contains(r.Stdout, "Ready:") {
		t.Errorf("confirm after the send-back:\n%s", r.Stdout)
	}
	r = reply("Yes, hand it over.")
	for _, want := range []string{"Handing this over to be built.", "Ready: the change folder passes the four gates (2 builders agree on all 2 requirements).",
		"Capabilities: chat-picker, outbox", "Only opener@example.com can confirm.", "t12-cc confirm --home " + p.Home + " --id " + id} {
		if !strings.Contains(r.Stdout, want) {
			t.Errorf("ready output lacks %q:\n%s", want, r.Stdout)
		}
	}
	st = p.state(id)
	if st["status"] != "ready" {
		t.Fatalf("state %v", st)
	}

	counts := map[string]int{}
	var total float64
	for _, u := range st["usage"].([]any) {
		u := u.(map[string]any)
		counts[u["kind"].(string)]++
		total += u["cost_usd"].(float64)
	}
	if counts["turn"] != 8 || counts["spec-writer"] != 2 || counts["builder"] != 4 || counts["comparison"] != 2 || total < 0.179 || total > 0.181 {
		t.Errorf("usage by kind %v, total %v", counts, total)
	}
	status := p.cc("", "status", "--id", id).Stdout
	if !strings.Contains(status, "status:    ready") || !strings.Contains(status, "usage:     16 sessions, $0.1800") ||
		!strings.Contains(status, "gates:     1 pass, 2 pass, 3 pass, 4 pass") {
		t.Errorf("status:\n%s", status)
	}
	shown := p.cc("", "show", "--id", id).Stdout
	for _, want := range []string{"[turn 0] PERSON: Reps want to untick chats", "sent back by the builders before the person saw it", "=== specs/outbox/spec.md ===",
		"with 3 messages waiting"} {
		if !strings.Contains(shown, want) {
			t.Errorf("show lacks %q", want)
		}
	}

	log := read(t, p.Log)
	for _, want := range []string{`"--no-tools"`, `"--profile","t12-worker"`, `"--system-prompt"`, `"name":"contact_person"`, `"name":"change"`, `"name":"tests"`, `"name":"verdicts"`} {
		if !strings.Contains(log, want) {
			t.Errorf("the fake omp's log lacks %s", want)
		}
	}
	if strings.Contains(log, `"--tools"`) {
		t.Error("a session got built-in tools")
	}

	other := p.exec(bins.cc, "", p.ccArgs([]string{"confirm", "--id", id, "--queue", p.Queue})...)
	if other.Code != 0 {
		t.Fatalf("the opener could not confirm:\n%s", other.out())
	}
	for _, want := range []string{"Confirmed " + id, "Branch changes/" + id, "chatbridge/changes/" + id + "/proposal.md", "chatbridge/specs/project.md",
		"Next: t12-queue --home " + p.Home + " --queue " + p.Queue} {
		if !strings.Contains(other.Stdout, want) {
			t.Errorf("confirm output lacks %q:\n%s", want, other.Stdout)
		}
	}
	if status := git(t, p.Repo, "status", "--porcelain"); status != "" {
		t.Errorf("the project repo is dirty after confirm:\n%s", status)
	}
	files := git(t, p.Repo, "ls-tree", "-r", "--name-only", "changes/"+id)
	for _, want := range []string{"chatbridge/changes/" + id + "/map.md", "chatbridge/changes/" + id + "/decisions.md",
		"chatbridge/changes/" + id + "/specs/chat-picker/spec.md", "chatbridge/changes/" + id + "/specs/outbox/spec.md"} {
		if !strings.Contains(files, want) {
			t.Errorf("branch lacks %s:\n%s", want, files)
		}
	}
	if st := p.state(id); st["status"] != "confirmed" {
		t.Errorf("state %v", st)
	}

	var ids []string
	entries, _ := os.ReadDir(p.Queue)
	for _, e := range entries {
		ids = append(ids, strings.TrimSuffix(e.Name(), ".json"))
	}
	if strings.Join(ids, ",") != id+"-chat-picker,"+id+"-outbox" {
		t.Fatalf("queue: %v", ids)
	}
	var task map[string]any
	if err := json.Unmarshal([]byte(read(t, filepath.Join(p.Queue, ids[0]+".json"))), &task); err != nil {
		t.Fatal(err)
	}
	if task["base"] != "changes/"+id || task["project"] != "chatbridge" || len(task["acceptance_criteria"].([]any)) != 2 || task["touches"] != nil {
		t.Errorf("task %v", task)
	}
	for _, taskID := range ids {
		out := p.run(bins.t12, "", "prepare", "--home", p.Home, "--task", filepath.Join(p.Queue, taskID+".json")).out()
		if !strings.Contains(out, "ready: task="+taskID) {
			t.Errorf("prepare of %s:\n%s", taskID, out)
		}
		run, err := model.ReadRun(p.H, taskID)
		if err != nil {
			t.Fatal(err)
		}
		src := run["source"].(map[string]any)
		if run["project"] != "chatbridge" || run["base"] != "changes/"+id || src["adapter"] != "context" || src["ref"] != id ||
			len(run["acceptance_criteria"].([]any)) == 0 {
			t.Errorf("run record of %s: project %v base %v source %v", taskID, run["project"], run["base"], run["source"])
		}
	}

	early := p.exec(bins.cc, "", "archive", "--home", p.Home, "--id", id, "--repo", p.Repo)
	if early.Code != 1 || !strings.Contains(early.Stderr, "is not in the history of main yet") {
		t.Errorf("archive before the merge: %d\n%s", early.Code, early.out())
	}
	git(t, p.Repo, "merge", "--no-ff", "-qm", "merge the change", "changes/"+id)
	r = p.run(bins.cc, "", "archive", "--home", p.Home, "--id", id, "--repo", p.Repo)
	for _, want := range []string{"Archived " + id + " on branch archive/" + id, "folded into chatbridge/specs/chat-picker/spec.md",
		"folded into chatbridge/specs/outbox/spec.md", "Merge archive/" + id + " into main like any change."} {
		if !strings.Contains(r.Stdout, want) {
			t.Errorf("archive output lacks %q:\n%s", want, r.Stdout)
		}
	}
	spec := git(t, p.Repo, "show", "archive/"+id+":chatbridge/specs/outbox/spec.md")
	if !strings.HasPrefix(spec, "# outbox\n\n## Requirements\n\n### Requirement: Dropped messages are counted") {
		t.Errorf("living spec:\n%s", spec)
	}
	if st := p.state(id); st["status"] != "archived" {
		t.Errorf("state %v", st)
	}
}

func TestChatRunsAConversationFromTheTerminalAndLeavesItResumable(t *testing.T) {
	t.Parallel()
	p := newProject(t)
	r := p.cc("Tell me more.\n.\nIt matters\nfor the reps.\n.\nYes.\n", "chat", "--repo", p.Repo, "--project", "chatbridge", "--request", "Reps want to untick chats")
	id := p.conversation()
	for _, want := range []string{"Thanks, I read your request", "So unticking a chat stops its new messages.", "should messages that are already waiting be dropped?",
		"The conversation is saved. Continue with: t12-cc chat --home " + p.Home + " --id " + id} {
		if !strings.Contains(r.Stdout, want) {
			t.Errorf("chat output lacks %q:\n%s", want, r.Stdout)
		}
	}
	if st := p.state(id); st["status"] != "drafting" || st["paused_for"] != "person-reply" || st["turns"] != float64(4) {
		t.Fatalf("state %v", st)
	}
	r = p.cc("Yes.\n.\n", "chat", "--id", id)
	for _, want := range []string{"Shall I hand this over", "The conversation is ready."} {
		if !strings.Contains(r.Stdout, want) {
			t.Errorf("resume output lacks %q:\n%s", want, r.Stdout)
		}
	}
	if st := p.state(id); st["status"] != "ready" {
		t.Errorf("state %v", st)
	}
	git(t, p.Repo, "config", "user.email", "other@example.com")
	denied := p.exec(bins.cc, "", p.ccArgs([]string{"confirm", "--id", id})...)
	if denied.Code != 1 || !strings.Contains(denied.Stderr, "only the person who opened conversation") {
		t.Errorf("confirm by someone else: %d\n%s", denied.Code, denied.out())
	}
	p.run(bins.cc, "", p.ccArgs([]string{"confirm", "--id", id, "--as-opener-override"})...)
	if _, err := os.Stat(filepath.Join(p.Home, "queue", id+"-chat-picker.json")); err != nil {
		t.Errorf("the override did not write the default queue: %v", err)
	}
}

func TestAMissingOmpIsAClearErrorAndTheConversationCanBeRetried(t *testing.T) {
	t.Parallel()
	p := newProject(t)
	r := p.exec(bins.cc, "", "start", "--home", p.Home, "--repo", p.Repo, "--project", "chatbridge", "--request", "Reps want to untick chats",
		"--omp-cmd", filepath.Join(p.Root, "no-such-omp"))
	if r.Code != 1 || !strings.Contains(r.Stderr, "cannot start omp") || !strings.Contains(r.Stderr, "t12-cc resume --home") {
		t.Fatalf("start with no omp: %d\n%s", r.Code, r.out())
	}
	id := p.conversation()
	retry := p.run(bins.cc, "", p.ccArgs([]string{"reply", "--id", id})...)
	if !strings.Contains(retry.Stdout, "Thanks, I read your request") {
		t.Errorf("retry:\n%s", retry.out())
	}
	unsupported := p.exec(bins.cc, "", "start", "--home", filepath.Join(p.Root, "home2"), "--repo", p.Repo, "--project", "chatbridge", "--request", "x",
		"--file", filepath.Join(p.Root, "photo.png"))
	if unsupported.Code != 1 || !strings.Contains(unsupported.Stderr, "the type .png is not supported") {
		t.Errorf("unsupported input: %d\n%s", unsupported.Code, unsupported.out())
	}
}

func TestResumeMayFollowItsFlagsLikeEveryOtherCommand(t *testing.T) {
	t.Parallel()
	p := newProject(t)
	p.cc("", "start", "--repo", p.Repo, "--project", "chatbridge", "--request", "Reps want to untick chats")
	id := p.conversation()
	r := p.exec(bins.cc, "", "--home", p.Home, "--omp-cmd", bins.fakeomp, "resume", "--id", id)
	if r.Code != 1 || !strings.Contains(r.Stderr, "waits for the person's answer") {
		t.Errorf("resume after its flags: exit %d\n%s", r.Code, r.out())
	}
}
