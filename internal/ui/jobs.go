package ui

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/cone-labs/turbo-12f/internal/orchestrator"
	"github.com/cone-labs/turbo-12f/internal/project"
	"github.com/cone-labs/turbo-12f/internal/record"
	rolecontext "github.com/cone-labs/turbo-12f/internal/roles/context"
	"github.com/cone-labs/turbo-12f/internal/safego"
)

type jobs struct {
	mu      sync.Mutex
	byID    map[string]*job
	prepare func(slot jobSlot, command string, override *project.RoleModel) ([]string, func(), error)

	externallyLocked func(slot jobSlot) bool
}

type job struct {
	isRunning bool
	starting  bool
	failed    string
	note      string
	kind      string
	pid       int
	startedAt int64
	ended     chan struct{}
	paused    *haltView
	stopped   *haltView
	live      *liveBuffer
}

type liveBuffer struct {
	mu      sync.Mutex
	max     int
	lines   []string
	partial string
	streams []*liveStream
	seq     uint64
}

func newLiveBuffer(maxLines int) *liveBuffer {
	return &liveBuffer{max: maxLines}
}

func (b *liveBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.feedLocked(&b.partial, p)
	return len(p), nil
}

type liveStream struct {
	b       *liveBuffer
	partial string
}

func (b *liveBuffer) stream() *liveStream {
	st := &liveStream{b: b}
	b.mu.Lock()
	b.streams = append(b.streams, st)
	b.mu.Unlock()
	return st
}

func (st *liveStream) Write(p []byte) (int, error) {
	st.b.mu.Lock()
	defer st.b.mu.Unlock()
	st.b.feedLocked(&st.partial, p)
	return len(p), nil
}

func (b *liveBuffer) feedLocked(partial *string, p []byte) {
	s := strings.ReplaceAll(string(p), "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	parts := strings.Split(*partial+s, "\n")
	*partial = parts[len(parts)-1]
	for _, raw := range parts[:len(parts)-1] {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		if len(line) > 256 {
			line = line[:253] + "..."
		}
		b.lines = append(b.lines, line)
		if len(b.lines) > b.max {
			b.lines = b.lines[len(b.lines)-b.max:]
		}
		b.seq++
	}
}

func truncateLineRunes(s string, maxRunes int) string {
	if len(s) <= maxRunes {
		return s
	}
	r := []rune(s)
	if len(r) <= maxRunes {
		return s
	}
	if maxRunes <= 3 {
		return string(r[:maxRunes])
	}
	return string(r[:maxRunes-3]) + "..."
}

func (b *liveBuffer) snapshot() ([]string, uint64) {
	if b == nil {
		return nil, 0
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	out := make([]string, len(b.lines), len(b.lines)+1)
	copy(out, b.lines)
	for _, partial := range b.partials() {
		if partial = strings.TrimSpace(partial); partial != "" {
			out = append(out, truncateLineRunes(partial, 256))
		}
	}
	if b.max > 0 && len(out) > b.max {
		out = out[len(out)-b.max:]
	}
	return out, b.seq
}

func (b *liveBuffer) partials() []string {
	out := make([]string, 0, 1+len(b.streams))
	out = append(out, b.partial)
	for _, st := range b.streams {
		out = append(out, st.partial)
	}
	return out
}

const maxFailedLines = 40

func tailLines(lines []string, limit int) []string {
	if len(lines) == 0 || limit <= 0 {
		return nil
	}
	out := make([]string, 0, min(len(lines), limit))
	for i := len(lines) - 1; i >= 0 && len(out) < limit; i-- {
		line := strings.TrimSpace(lines[i])
		if line == "" {
			continue
		}
		line = truncateLineRunes(line, 256)
		out = append(out, line)
	}
	if len(out) == 0 {
		return nil
	}
	slices.Reverse(out)
	return out
}

func (j job) failureLines() []string {
	if j.isRunning || j.failed == "" || j.live == nil {
		return nil
	}
	lines, _ := j.live.snapshot()
	return tailLines(lines, maxFailedLines)
}

type liveActivity struct {
	Action    string                  `json:"action"`
	Label     string                  `json:"label"`
	Detail    string                  `json:"detail"`
	StartedAt int64                   `json:"startedAt,omitempty"`
	Lines     []string                `json:"lines,omitempty"`
	Steps     []rolecontext.TraceStep `json:"steps,omitempty"`
}

func (j *jobs) get(id string) job {
	j.mu.Lock()
	defer j.mu.Unlock()
	if jb := j.byID[id]; jb != nil {
		return *jb
	}
	return job{}
}

type jobSlot struct {
	key   string
	req   string
	locks []record.RequestLock
	by    string
}

func (j jobSlot) as(by string) jobSlot { j.by = by; return j }

func actionSlot(req string) jobSlot {
	return jobSlot{key: req, req: req, locks: []record.RequestLock{record.LockContext, record.LockAsk, record.LockConfirm, record.LockRelease}}
}

func buildSlot(req string) jobSlot {
	return jobSlot{key: runJob(req), req: req, locks: []record.RequestLock{record.LockRun}}
}

func localSlot(key string) jobSlot { return jobSlot{key: key} }

func (s *Server) command(by, id string, args ...string) error {
	return s.start(actionSlot(id).as(by), "", jobSlot{}, args...)
}

var errBlocked = errors.New("blocked by a running job")

var errDraining = errors.New("the factory is restarting for an update; retry in a moment")

func (s *Server) start(slot jobSlot, note string, blockedBy jobSlot, args ...string) error {
	return s.startWithCleanup(slot, note, blockedBy, nil, args...)
}

func (s *Server) startWithCleanup(slot jobSlot, note string, blockedBy jobSlot, cleanup func(), args ...string) error {
	return s.startWithOptions(slot, note, blockedBy, cleanup, nil, args...)
}

func (s *Server) startWithOptions(slot jobSlot, note string, blockedBy jobSlot, cleanup func(), agentOverride *project.RoleModel, args ...string) error {
	return s.startWithCallbacks(slot, note, blockedBy, cleanup, agentOverride, nil, args...)
}

func (s *Server) startWithCallbacks(slot jobSlot, note string, blockedBy jobSlot, cleanup func(), agentOverride *project.RoleModel, onSuccess func(), args ...string) error {
	live := newLiveBuffer(80)
	jb := &job{isRunning: true, starting: true, note: note, kind: args[0], startedAt: time.Now().Unix(), ended: make(chan struct{}), live: live}
	prev, err := s.reserveJob(slot, blockedBy, jb)
	if err != nil {
		return err
	}
	logFile := s.state().NewLogWriter(slot.key, func(err error) { fmt.Fprintf(s.Log, "t12 ui: job log %s: %v\n", slot.key, err) })
	fmt.Fprintf(logFile, "\n== %s t12 %s\n", time.Now().UTC().Format(time.RFC3339), strings.Join(args, " "))
	var tail bytes.Buffer
	cmd := exec.Command(s.T12, args...)
	cmd.Stdout = io.MultiWriter(logFile.Stream(), live.stream())
	cmd.Stderr = io.MultiWriter(logFile.Stream(), &tail, live.stream())
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	env, release, err := s.jobCommandEnv(slot, args[0], agentOverride)
	if err != nil {
		logFile.Close()
		s.abortStart(slot.key, jb, prev)
		return err
	}
	cmd.Env = append(env, "T12_UI_PROGRESS=1")
	if err := cmd.Start(); err != nil {
		release()
		logFile.Close()
		s.abortStart(slot.key, jb, prev)
		return fmt.Errorf("cannot start t12: %w", err)
	}
	s.publishStart(jb, cmd.Process.Pid)
	safego.Go(s.Log, "t12 ui: job "+args[0], func() {
		if cleanup != nil {
			defer cleanup()
		}
		err := cmd.Wait()
		release()
		succeeded := err == nil
		logFile.Close()
		func() {
			s.jobs.mu.Lock()
			defer s.jobs.mu.Unlock()
			jb.isRunning = false
			switch {
			case succeeded:
				jb.paused, jb.stopped = nil, nil
			case jb.paused == nil && jb.stopped == nil:
				lines, _ := live.snapshot()
				jb.failed = jobFailureMessageWithLines(tail.String(), lines, err)
			}
			close(jb.ended)
		}()
		if succeeded && onSuccess != nil {
			onSuccess()
		}
	})
	return nil
}

func (s *Server) reserveJob(slot, blockedBy jobSlot, jb *job) (*job, error) {
	slotExternal := slot.key != "" && s.slotExternallyLocked(slot)
	blockedExternal := blockedBy.key != "" && s.slotExternallyLocked(blockedBy)
	s.jobs.mu.Lock()
	defer s.jobs.mu.Unlock()
	if s.drain.phase != phaseServing {
		return nil, errDraining
	}
	if s.jobs.byID == nil {
		s.jobs.byID = map[string]*job{}
	}
	if slotExternal || s.slotRunningLocked(slot) {
		return nil, errors.New("the factory is still working on the last action for this conversation; wait for it")
	}
	if blockedBy.key != "" && (blockedExternal || s.slotRunningLocked(blockedBy)) {
		return nil, errBlocked
	}
	prev := s.jobs.byID[slot.key]
	s.jobs.byID[slot.key] = jb
	return prev, nil
}

func (s *Server) abortStart(key string, jb, prev *job) {
	s.jobs.mu.Lock()
	defer s.jobs.mu.Unlock()
	if s.jobs.byID[key] == jb {
		if prev != nil {
			s.jobs.byID[key] = prev
		} else {
			delete(s.jobs.byID, key)
		}
	}
	jb.isRunning, jb.starting = false, false
	close(jb.ended)
}

func (s *Server) publishStart(jb *job, pid int) {
	s.jobs.mu.Lock()
	jb.pid, jb.starting = pid, false
	closing := s.drain.phase == phaseClosing || s.drain.phase == phaseClosed
	halted := jb.paused != nil || jb.stopped != nil
	ended := jb.ended
	s.jobs.mu.Unlock()
	if closing || halted {
		go terminate(pid, ended, haltGrace)
	}
}

func (s *Server) jobCommandEnv(slot jobSlot, command string, agentOverride *project.RoleModel) ([]string, func(), error) {
	if s.jobs.prepare != nil {
		return s.jobs.prepare(slot, command, agentOverride)
	}
	env, err := s.jobEnv(agentOverride)
	if err != nil {
		return nil, nil, err
	}
	return s.personalEnv(slot, command, env)
}

func truncateFailureRunes(s string, maxRunes int) string {
	if len(s) <= maxRunes {
		return s
	}
	r := []rune(s)
	if len(r) <= maxRunes {
		return s
	}
	return string(r[:maxRunes])
}

func isExitOutcome(err error) bool {
	var exit *exec.ExitError
	return errors.As(err, &exit) && exit.ExitCode() == orchestrator.ExitOutcome
}

func isBareExitStatus(msg string) bool {
	rest, ok := strings.CutPrefix(strings.ToLower(strings.TrimSpace(msg)), "exit status ")
	if !ok || rest == "" {
		return false
	}
	for _, r := range rest {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func jobFailureMessage(stderr string, err error) string {
	return jobFailureMessageWithLines(stderr, nil, err)
}

func jobFailureMessageWithLines(stderr string, lines []string, err error) string {
	if isExitOutcome(err) {
		return err.Error()
	}
	msg := strings.TrimSpace(stderr)
	if msg == "" && len(lines) > 0 && (err == nil || isBareExitStatus(err.Error())) {
		for _, raw := range lines {
			if trimmed := strings.TrimSpace(raw); strings.HasPrefix(trimmed, "panic:") {
				return truncateFailureRunes(trimmed, 400)
			}
		}
		for i := len(lines) - 1; i >= 0; i-- {
			if trimmed := strings.TrimSpace(lines[i]); trimmed != "" {
				return truncateFailureRunes(trimmed, 400)
			}
		}
	}
	if msg == "" {
		if err != nil {
			return err.Error()
		}
		return ""
	}
	for _, line := range strings.Split(msg, "\n") {
		if trimmed := strings.TrimSpace(line); strings.HasPrefix(trimmed, "panic:") {
			return truncateFailureRunes(trimmed, 400)
		}
	}
	if i := strings.LastIndex(msg, "\n"); i >= 0 && len(msg) > 400 {
		msg = strings.TrimSpace(msg[i+1:])
	}
	if err != nil {
		return cmp.Or(msg, err.Error())
	}
	return msg
}

func runJob(id string) string { return "run-" + id }

func (s *Server) slotExternallyLocked(slot jobSlot) bool {
	if s.jobs.externallyLocked != nil {
		return s.jobs.externallyLocked(slot)
	}
	return s.Home.RequestLockedAny(slot.locks, slot.req)
}

func (s *Server) slotRunningLocked(slot jobSlot) bool {
	if slot.key == "" {
		return false
	}
	jb := s.jobs.byID[slot.key]
	return jb != nil && jb.isRunning
}

func (s *Server) actionBusy(id string) bool {
	if s.Cloud != nil {
		return s.cloudJob(id).isRunning
	}
	return s.jobs.get(id).isRunning || s.slotExternallyLocked(actionSlot(id))
}

func (s *Server) buildBusy(id string) bool {
	if s.Cloud != nil {
		return s.cloudJob(runJob(id)).isRunning
	}
	return s.jobs.get(runJob(id)).isRunning || s.slotExternallyLocked(buildSlot(id))
}

func (s *Server) activeActionOf(id string) string {
	if s.Cloud != nil {
		if jb := s.cloudJob(id); jb.isRunning && jb.kind != "" {
			return jb.kind
		}
		if jb := s.cloudJob(runJob(id)); jb.isRunning {
			return "run"
		}
		return ""
	}
	if jb := s.jobs.get(id); jb.isRunning && jb.kind != "" {
		return jb.kind
	}
	if jb := s.jobs.get(runJob(id)); jb.isRunning {
		return "run"
	}
	switch {
	case s.Home.RequestLocked(record.LockConfirm, id):
		return "confirm"
	case s.Home.RequestLocked(record.LockAsk, id):
		return "ask"
	case s.Home.RequestLocked(record.LockRun, id):
		return "run"
	case s.Home.RequestLocked(record.LockRelease, id):
		return "release"
	case s.Home.RequestLocked(record.LockContext, id):
		return "ask"
	default:
		return ""
	}
}

func actionMeta(action string) (label, fallbackDetail string) {
	switch action {
	case "ask":
		return "Context creator is working", "Reading your message and updating the plan"
	case "confirm":
		return "Setting up project & running checks", "Preparing repository and verifying project gate"
	case "run":
		return "Factory build is running", "Planning and building the parts"
	case "release":
		return "Running release action", "Checking release gate and updating staging"
	case "request":
		return "Updating attached issues", "Refreshing issue context"
	case "change":
		return "Updating decision", "Recording your change"
	case "approve":
		return "Recording approval", "Updating part state"
	default:
		return "Factory is working", "Running step"
	}
}

func cleanProgressLine(line string) string {
	for _, prefix := range []string{"project-gate: ", "setup: ", "context: ", "confirm: "} {
		if after, ok := strings.CutPrefix(line, prefix); ok {
			return strings.TrimSpace(after)
		}
	}
	return line
}

func (s *Server) liveActivityOf(id string) *liveActivity {
	var jb job
	if s.Cloud != nil {
		if r := s.cloudJob(runJob(id)); r.isRunning {
			jb = r
		} else if a := s.cloudJob(id); a.isRunning {
			jb = a
		}
	} else {
		if r := s.jobs.get(runJob(id)); r.isRunning {
			jb = r
		} else if a := s.jobs.get(id); a.isRunning {
			jb = a
		}
	}
	action := jb.kind
	if action == "" {
		action = s.activeActionOf(id)
	}
	if action == "" {
		return nil
	}
	label, detail := actionMeta(action)
	lines, _ := jb.live.snapshot()
	if len(lines) > 0 {
		detail = cleanProgressLine(lines[len(lines)-1])
	}
	act := &liveActivity{
		Action:    action,
		Label:     label,
		Detail:    detail,
		StartedAt: jb.startedAt,
	}
	if len(lines) > 0 {
		act.Lines = lines
	}
	if action == "ask" {
		act.Steps = rolecontext.LiveSteps(s.Home, id)
	}
	return act
}
