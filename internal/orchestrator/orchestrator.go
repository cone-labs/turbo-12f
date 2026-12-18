package orchestrator

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/cone-labs/turbo-12f/internal/gitio"
	"github.com/cone-labs/turbo-12f/internal/record"
	"github.com/cone-labs/turbo-12f/internal/roles/strategist"
)

const (
	Analyze      = "analyze"
	Engineer     = "engineer"
	QC           = "qc"
	UICheck      = "ui-check"
	Deslop       = "deslop"
	RedTeam      = "red-team"
	CodeReview   = "code-review"
	Policy       = "merge-policy"
	Merge        = "merge"
	DeployDryRun = "deploy-dry-run"
	Release      = "release"
	SRE          = "sre"
)

const ReleaseLane = "release"

const (
	EvTaskAdded      = "task-added"
	EvLaneSplit      = "lane-split"
	EvLaneSuperseded = "lane-superseded"
	EvSendBack       = "send-back"
	EvLaneOpen       = "lane-opened"
	EvParked         = "lane-parked"
	EvRetried        = "step-retried"
)

type Ctx struct {
	Home     record.Home
	Request  string
	Lane     string
	Task     strategist.Task
	Tasks    []strategist.Task
	Repo     string
	Staging  string
	Branch   string
	Worktree string
	Base     string
	Resume   string
}

const (
	EscalationTechnical     = "technical"
	EscalationUnrecoverable = "unrecoverable"
)

type Outcome struct {
	Verdict       record.Verdict
	Findings      []record.Finding
	Conflict      bool
	Detail        map[string]any
	Split         []strategist.Task
	Parked        bool
	Question      string
	Options       []string
	Recommended   string
	Technical     string
	Category      string
	Asker         string
	FixByEngineer bool
}

type StepFunc func(Ctx) (Outcome, error)

type Config struct {
	Home                 record.Home
	Request              string
	Repo                 string
	Staging              string
	FixAttempts          int
	Tokens               int
	Tasks                []strategist.Task
	Rules                strategist.Rules
	Capacity             Capacity
	Overlap              string
	QuietWindow          time.Duration
	Strategist           func(StrategistCall) (StrategistChoice, error)
	LiveCapacity         func() (Capacity, error)
	StepRetries          int
	AnswerQuestions      int
	AutoResolveTechnical bool
	AutoResolveCap       int
	Asked                func(c Ctx, asker, question string)
	Paused               func(lane, step, reason string)
	OnSlot               func(SlotState)
	OnMergeQueue         func(MergeQueueState)
	MaxSprint            int
	ReleaseStale         func() (bool, error)
	ClearFixLanes        func(fixes map[string]string) (map[string]string, error)
}

var LiveCapacityEvery = 15 * time.Second

type StrategistCall struct {
	Ctx      Ctx
	Step     string
	Findings []record.Finding
	Repeat   bool
}

type StrategistChoice struct {
	Route, Guidance, Reason string
}

var ErrBlocked = errors.New("request blocked")

const ExitOutcome = 4

var ErrWaiting = errors.New("waiting for approval")

func Run(ctx context.Context, cfg Config, steps map[string]StepFunc) error {
	events, err := cfg.Home.Events(cfg.Request)
	if err != nil {
		return err
	}
	flow := FlowOf(events)
	for _, s := range append(slices.Clone(flow.Steps), Release) {
		if steps[s] == nil {
			return fmt.Errorf("no role wired for step %q", s)
		}
	}
	tasks, err := taskList(cfg)
	if err != nil {
		return err
	}
	pool, err := tokenPool(cfg, tasks)
	if err != nil {
		return err
	}
	r := &run{ctx: ctx, cfg: cfg, flow: flow, steps: steps, slots: newSlots(cfg.Capacity, cfg.OnSlot), tokens: pool, tasks: tasks, locks: newFileLocks(), queue: mergeQueue{onEvent: cfg.OnMergeQueue}, parked: map[string]bool{}}
	stop := make(chan struct{})
	var liveWG sync.WaitGroup
	if cfg.LiveCapacity != nil {
		liveWG.Go(func() {
			tick := time.NewTicker(LiveCapacityEvery)
			defer tick.Stop()
			for {
				select {
				case <-stop:
					return
				case <-tick.C:
					if c, err := cfg.LiveCapacity(); err == nil {
						r.slots.resize(c)
					}
				}
			}
		})
	}
	defer func() {
		close(stop)
		liveWG.Wait()
	}()
	for {
		if err := r.stopped(); err != nil {
			return err
		}
		if err := r.lanes(); err != nil {
			return err
		}
		if len(r.parked) > 0 {
			ready, err := r.hasReadyLane()
			if err != nil {
				return err
			}
			if ready {
				continue
			}
			return fmt.Errorf("%w: %d lane(s) wait for a person's OK", ErrWaiting, len(r.parked))
		}
		if r.last.Request == "" {
			done, err := anyDone(cfg)
			if err != nil {
				return err
			}
			if !done {
				return fmt.Errorf("%w: every task is paused as a Problem", ErrBlocked)
			}
		}
		if cfg.MaxSprint > 0 {
			deferred, err := hasDeferredSprintTasks(cfg, r.tasks)
			if err != nil {
				return err
			}
			if deferred {
				return nil
			}
		}
		hasUnmerged, err := r.hasUnmergedLane()
		if err != nil {
			return err
		}
		if hasUnmerged {
			cleared, err := r.clearStaleFixLanes()
			if err != nil {
				return err
			}
			if !cleared {
				return nil
			}
			continue
		}
		state, err := laneState(cfg.Home, cfg.Request, ReleaseLane)
		if err != nil {
			return err
		}
		if state.done[Release] {
			merged, err := mergedAfterRelease(cfg)
			if err != nil {
				return err
			}
			if !merged {
				stale := false
				if cfg.ReleaseStale != nil {
					if stale, err = cfg.ReleaseStale(); err != nil {
						return err
					}
				}
				if !stale {
					ready, err := r.hasReadyLane()
					if err != nil || !ready {
						return err
					}
					continue
				}
			}
		}
		stepCtx := r.last
		if stepCtx.Request == "" {
			stepCtx = Ctx{Home: cfg.Home, Request: cfg.Request, Repo: cfg.Repo, Staging: cfg.Staging}
		}
		stepCtx.Lane, stepCtx.Task = ReleaseLane, strategist.Task{ID: ReleaseLane}
		if err := r.stopped(); err != nil {
			return err
		}
		if err := cfg.Home.StepStarted(cfg.Request, ReleaseLane, Release); err != nil {
			return err
		}
		out, err := steps[Release](stepCtx)
		if err != nil {
			return blocked(cfg, ReleaseLane, Release, err.Error())
		}
		if out.Verdict != record.Pass {
			return blocked(cfg, ReleaseLane, Release, summary(out.Findings, "the release step did not pass"))
		}
		if err := cfg.Home.StepDone(cfg.Request, ReleaseLane, Release, withBy(out.Detail)); err != nil {
			return err
		}
		ready, err := r.hasReadyLane()
		if err != nil || !ready {
			return err
		}
	}
}

func (r *run) clearStaleFixLanes() (bool, error) {
	if r.cfg.ClearFixLanes == nil {
		return false, nil
	}
	events, err := r.cfg.Home.Events(r.cfg.Request)
	if err != nil {
		return false, err
	}
	flow := FlowOf(events)
	fixes := map[string]string{}
	for _, task := range r.tasks {
		if laneStateFrom(events, flow, task.ID).isFinished {
			continue
		}
		fixed := ""
		for _, e := range events {
			if e.Type == EvTaskAdded && e.Lane == task.ID {
				fixed, _ = e.Detail["fixes"].(string)
			}
		}
		if fixed == "" {
			return false, nil
		}
		fixes[task.ID] = fixed
	}
	if len(fixes) == 0 {
		return false, nil
	}
	cleared, err := r.cfg.ClearFixLanes(fixes)
	if err != nil || len(cleared) == 0 {
		return false, err
	}
	for lane, reason := range cleared {
		if err := SupersedeLanes(r.cfg.Home, r.cfg.Request, []string{lane}, reason, "factory:release"); err != nil {
			return false, err
		}
	}
	return true, nil
}

func (r *run) hasUnmergedLane() (bool, error) {
	events, err := r.cfg.Home.Events(r.cfg.Request)
	if err != nil {
		return false, err
	}
	flow := FlowOf(events)
	return slices.ContainsFunc(slices.Clone(r.tasks), func(task strategist.Task) bool {
		return !laneStateFrom(events, flow, task.ID).isFinished
	}), nil
}

func (r *run) hasReadyLane() (bool, error) {
	cfg := r.cfg
	events, err := cfg.Home.Events(cfg.Request)
	if err != nil {
		return false, err
	}
	flow := FlowOf(events)
	for _, task := range slices.Clone(r.tasks) {
		if r.parked[task.ID] {
			continue
		}
		if cfg.MaxSprint > 0 && task.Sprint > cfg.MaxSprint {
			continue
		}
		state := laneStateFrom(events, flow, task.ID)
		if state.isFinished || state.isPaused {
			continue
		}
		if pausedDeps(events, flow, r.tasks, task) != "" {
			continue
		}
		if r.depsDone(events, flow, task) {
			return true, nil
		}
	}
	return false, nil
}

type run struct {
	ctx     context.Context
	cfg     Config
	flow    Flow
	steps   map[string]StepFunc
	slots   *slots
	tokens  *pool
	tasks   []strategist.Task
	tasksMu sync.RWMutex
	locks   *fileLocks
	queue   mergeQueue
	openMu  sync.Mutex
	last    Ctx
	parked  map[string]bool
}

type laneResult struct {
	id    string
	ctx   Ctx
	split []strategist.Task
	err   error
}

var laneAnswerPoll = 3 * time.Second

func (r *run) lanes() error {
	results := make(chan laneResult)
	running := map[string]bool{}
	var firstErr error
	var poll *time.Ticker
	var pollC <-chan time.Time
	stopPoll := func() {
		if poll != nil {
			poll.Stop()
			poll = nil
			pollC = nil
		}
	}
	defer stopPoll()
	for {
		hasPaused := false
		if firstErr == nil {
			var err error
			hasPaused, err = r.startReady(running, results)
			if err != nil {
				firstErr = err
			}
		}
		if len(running) == 0 {
			return firstErr
		}
		if hasPaused && firstErr == nil {
			if poll == nil && laneAnswerPoll > 0 {
				poll = time.NewTicker(laneAnswerPoll)
				pollC = poll.C
			}
		} else {
			stopPoll()
		}
		select {
		case res := <-results:
			delete(running, res.id)
			switch {
			case errors.Is(res.err, errPaused):
			case errors.Is(res.err, errParked):
				r.parked[res.id] = true
			case res.err != nil:
				if firstErr == nil {
					firstErr = res.err
				}
			case len(res.split) > 0:
				if err := r.addSplit(res.id, res.split); err != nil && firstErr == nil {
					firstErr = err
				}
			default:
				r.last = res.ctx
			}
		case <-pollC:
		}
	}
}

func (r *run) stopped() error {
	if r.ctx.Err() != nil {
		return context.Cause(r.ctx)
	}
	return nil
}

func (r *run) startReady(running map[string]bool, results chan<- laneResult) (bool, error) {
	if err := r.stopped(); err != nil {
		return false, err
	}
	cfg := r.cfg
	events, err := cfg.Home.Events(cfg.Request)
	if err != nil {
		return false, err
	}
	flow := FlowOf(events)
	anyPaused := false
	for _, task := range slices.Clone(r.tasks) {
		if running[task.ID] || r.parked[task.ID] {
			continue
		}
		if cfg.MaxSprint > 0 && task.Sprint > cfg.MaxSprint {
			continue
		}
		state := laneStateFrom(events, flow, task.ID)
		if state.isFinished {
			continue
		}
		if state.isPaused {
			anyPaused = true
			continue
		}
		waits := pausedDeps(events, flow, r.tasks, task)
		if waits != "" {
			if waits != state.waitsOn {
				if _, err := cfg.Home.Append(cfg.Request, record.Event{Lane: task.ID, Type: record.EvProblem, Detail: map[string]any{
					"reason": "it depends on " + waits + ", which is paused", "waits_on": waits,
				}}); err != nil {
					return anyPaused, err
				}
			}
			continue
		}
		if !r.depsDone(events, flow, task) {
			continue
		}
		running[task.ID] = true
		chain := r.chain(task.ID, map[string]int{})
		go func() {
			step := ""
			defer func() {
				if p := recover(); p != nil {
					results <- laneResult{id: task.ID, err: r.parkPanicked(task.ID, step, p, debug.Stack())}
				}
			}()
			ctx, split, err := r.lane(task, state, chain, &step)
			results <- laneResult{id: task.ID, ctx: ctx, split: split, err: err}
		}()
	}
	return anyPaused, nil
}

const panicStackLimit = 4 << 10

func (r *run) parkPanicked(id, step string, panicked any, stack []byte) error {
	stack = stack[:min(len(stack), panicStackLimit)]
	value := fmt.Sprint(panicked)
	_, err := r.cfg.Home.Append(r.cfg.Request, record.Event{Lane: id, Step: step, Type: EvParked, Detail: map[string]any{
		"waiting_for": fmt.Sprintf("the lane %s crashed: %s; a person should look at it, then run the request again to try the step once more, or send the lane back", id, value),
		"panic":       value,
		"stack":       string(stack),
	}})
	if err != nil {
		return errors.Join(err, fmt.Errorf("lane %s panicked: %v", id, panicked))
	}
	return errParked
}

func (r *run) lane(task strategist.Task, state lane, chain int, step *string) (Ctx, []strategist.Task, error) {
	ctx, err := func() (Ctx, error) {
		r.openMu.Lock()
		defer r.openMu.Unlock()
		return openLane(r.cfg, task)
	}()
	if err != nil {
		return ctx, nil, err
	}
	split, err := r.runLane(ctx, state, chain, step)
	return ctx, split, err
}

func (r *run) addSplit(id string, split []strategist.Task) error {
	for _, t := range split {
		if _, err := r.cfg.Home.Append(r.cfg.Request, record.Event{Lane: t.ID, Type: EvTaskAdded, Detail: taskDetail(t)}); err != nil {
			return err
		}
	}
	if _, err := r.cfg.Home.Append(r.cfg.Request, record.Event{Lane: id, Type: EvLaneSplit, Detail: map[string]any{"into": taskIDs(split)}}); err != nil {
		return err
	}
	i := slices.IndexFunc(r.tasks, func(t strategist.Task) bool { return t.ID == id })
	r.tasksMu.Lock()
	r.tasks = slices.Insert(r.tasks, i+1, split...)
	r.tasksMu.Unlock()
	return nil
}

func (r *run) tasksSnapshot() []strategist.Task {
	r.tasksMu.RLock()
	defer r.tasksMu.RUnlock()
	return slices.Clone(r.tasks)
}

func (r *run) depsDone(events []record.Event, flow Flow, task strategist.Task) bool {
	for _, d := range task.DependsOn {
		if !r.finished(events, flow, d) {
			return false
		}
	}
	return true
}

func (r *run) finished(events []record.Event, flow Flow, id string) bool {
	if !slices.ContainsFunc(r.tasks, func(t strategist.Task) bool { return t.ID == id }) {
		return true
	}
	st := laneStateFrom(events, flow, id)
	if !st.isFinished {
		return false
	}
	for _, t := range r.tasks {
		if t.Parent == id {
			if !r.finished(events, flow, t.ID) {
				return false
			}
		}
	}
	return true
}

func (r *run) chain(id string, memo map[string]int) int {
	if n, ok := memo[id]; ok {
		return n
	}
	memo[id] = 1
	longest := 0
	for _, t := range r.tasks {
		if slices.Contains(t.DependsOn, id) {
			longest = max(longest, r.chain(t.ID, memo))
		}
	}
	memo[id] = 1 + longest
	return memo[id]
}

var (
	errPaused = errors.New("task paused")
	errParked = errors.New("lane parked")
)

type pool struct {
	mu          sync.Mutex
	size, spent int
}

func (p *pool) take() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.spent >= p.size {
		return false
	}
	p.spent++
	return true
}

func tokenPool(cfg Config, tasks []strategist.Task) (*pool, error) {
	p := &pool{}
	for _, t := range tasks {
		if t.Parent == "" {
			p.size += cfg.Tokens
		}
	}
	events, err := cfg.Home.Events(cfg.Request)
	if err != nil {
		return nil, err
	}
	for _, e := range events {
		if e.Type == EvSendBack && e.Detail["kind"] == "retry-token" && e.Detail["free"] != true {
			p.spent++
		}
	}
	return p, nil
}

func problem(cfg Config, lane, step, reason, findings string) error {
	detail := map[string]any{"reason": reason}
	if findings != "" {
		detail["findings"] = findings
	}
	if _, err := cfg.Home.Append(cfg.Request, record.Event{Lane: lane, Step: step, Type: record.EvProblem, Detail: detail}); err != nil {
		return err
	}
	if cfg.Paused != nil {
		cfg.Paused(lane, step, reason)
	}
	return nil
}

func pausedDeps(events []record.Event, flow Flow, tasks []strategist.Task, task strategist.Task) string {
	var paused []string
	for _, d := range task.DependsOn {
		for _, t := range tasks {
			if t.ID != d && t.Parent != d {
				continue
			}
			if laneStateFrom(events, flow, t.ID).isPaused {
				paused = append(paused, t.ID)
			}
		}
	}
	return strings.Join(paused, ", ")
}

func anyDone(cfg Config) (bool, error) {
	events, err := cfg.Home.Events(cfg.Request)
	if err != nil {
		return false, err
	}
	return slices.ContainsFunc(events, func(e record.Event) bool { return e.Type == record.EvLaneDone }), nil
}

func mergedAfterRelease(cfg Config) (bool, error) {
	events, err := cfg.Home.Events(cfg.Request)
	if err != nil {
		return false, err
	}
	release, merge := -1, -1
	for i, e := range events {
		if e.Type != record.EvStepDone || e.Detail["by"] != "orchestrator" {
			continue
		}
		switch e.Step {
		case Release:
			release = i
		case Merge:
			merge = i
		}
	}
	return merge > release, nil
}

func Paused(h record.Home, req string) (map[string]string, error) {
	events, err := h.Events(req)
	if err != nil {
		return nil, err
	}
	return pausedFrom(events), nil
}

func pausedFrom(events []record.Event) map[string]string {
	stuck, waiting := map[string]string{}, map[string]record.Event{}
	for _, e := range events {
		if e.Lane == "" {
			continue
		}
		switch e.Type {
		case record.EvProblem:
			if _, isWait := DependencyWait(e); isWait {
				waiting[e.Lane] = e
				continue
			}
			stuck[e.Lane], _ = e.Detail["reason"].(string)
		case record.EvAnswer:
			if e.Detail["by"] != answeredByFactory {
				delete(stuck, e.Lane)
			}
		case EvLaneSuperseded:
			delete(stuck, e.Lane)
			delete(waiting, e.Lane)
		}
	}
	out := maps.Clone(stuck)
	for id, e := range waiting {
		waits, _ := DependencyWait(e)
		for dep := range strings.SplitSeq(waits, ", ") {
			if _, ok := stuck[dep]; ok {
				out[id], _ = e.Detail["reason"].(string)
				break
			}
		}
	}
	return out
}

func rootHash(step string, fs []record.Finding) string {
	var keys []string
	for _, f := range fs {
		k := f.Rule
		if k == "" {
			k = f.ID
		}
		keys = append(keys, k)
	}
	slices.Sort(keys)
	sum := sha256.Sum256([]byte(step + "\n" + strings.Join(slices.Compact(keys), "\n")))
	return hex.EncodeToString(sum[:8])
}

func (r *run) runLane(ctx Ctx, state lane, chain int, at *string) ([]strategist.Task, error) {
	cfg := r.cfg
	id := ctx.Lane
	ctx.Resume = state.resume
	files := state.files
	holding, queued := false, false
	defer func() {
		if queued {
			r.queue.add(-1)
		}
		if holding {
			r.locks.release(id)
		}
	}()
	review := r.flow.Review()
	if state.done[review] && !state.done[Merge] {
		r.queue.add(1)
		queued = true
	}
	for i := 0; i < len(r.flow.Steps); i++ {
		step := r.flow.Steps[i]
		if state.done[step] {
			continue
		}
		*at = step
		if err := r.stopped(); err != nil {
			return nil, err
		}
		if step == Engineer {
			if err := syncWorktreeIfPending(cfg, id, &state, &ctx); err != nil {
				return nil, err
			}
		}
		if step == Engineer && cfg.Overlap == OverlapWait && len(files) > 0 && !holding {
			r.locks.acquire(id, files)
			holding = true
		}
		ctx.Tasks = r.tasksSnapshot()
		if err := cfg.Home.StepStarted(cfg.Request, id, step); err != nil {
			return nil, err
		}
		if step == DeployDryRun {
			r.queue.waitQuiet(cfg.QuietWindow)
		}
		call := func() (Outcome, error) {
			if step == Policy {
				return r.steps[step](ctx)
			}
			kind := slotOf(step)
			r.slots.acquire(kind, priority{isFix: ctx.Resume != "", chain: chain})
			defer r.slots.release(kind)
			return r.steps[step](ctx)
		}
		out, err := call()
		if serr := r.stopped(); serr != nil {
			return nil, serr
		}
		for n := 0; couldNotRun(out, err) && n < cfg.StepRetries; n++ {
			if _, aerr := cfg.Home.Append(cfg.Request, record.Event{Lane: id, Step: step, Type: EvRetried, Detail: map[string]any{
				"attempt": n + 1, "of": cfg.StepRetries, "reason": couldNotRunReason(out, err),
			}}); aerr != nil {
				return nil, aerr
			}
			out, err = call()
			if serr := r.stopped(); serr != nil {
				return nil, serr
			}
		}
		if err != nil {
			return nil, blocked(cfg, id, step, err.Error())
		}
		if out.Question != "" {
			if out.Category != EscalationUnrecoverable {
				if cfg.AutoResolveTechnical {
					capacity := cfg.AutoResolveCap
					if capacity <= 0 {
						capacity = 3
					}
					if state.answers < capacity {
						reply, err := autoResolveTechnical(cfg, id, step, out)
						if err != nil {
							return nil, err
						}
						state.answers++
						ctx.Resume = strings.TrimSpace(ctx.Resume + "\n\n" + reply)
						i--
						continue
					}
				} else if state.answers < cfg.AnswerQuestions {
					if err := answerForYou(cfg, id, step, out); err != nil {
						return nil, err
					}
					state.answers++
					ctx.Resume = strings.TrimSpace(ctx.Resume + "\n\n" + AnswerForYou)
					i--
					continue
				}
			}
			qDetail := map[string]any{"question": out.Question}
			if len(out.Options) > 0 {
				qDetail["options"] = out.Options
			}
			if out.Recommended != "" {
				qDetail["recommended"] = out.Recommended
			}
			if out.Technical != "" {
				qDetail["technical"] = out.Technical
			}
			if out.Category != "" {
				qDetail["category"] = out.Category
			}
			if _, err := cfg.Home.Append(cfg.Request, record.Event{Lane: id, Role: out.Asker, Step: step, Type: record.EvQuestion,
				Detail: qDetail}); err != nil {
				return nil, err
			}
			if cfg.Asked != nil {
				cfg.Asked(ctx, out.Asker, out.Question)
			}
		}
		if out.Parked {
			if _, err := cfg.Home.Append(cfg.Request, record.Event{Lane: id, Step: step, Type: EvParked, Detail: map[string]any{
				"waiting_for": summary(out.Findings, "a person's OK"),
			}}); err != nil {
				return nil, err
			}
			return nil, errParked
		}
		if step == Engineer {
			ctx.Base = gitio.AdvanceBase(cfg.Repo, ctx.Branch, cfg.Staging, ctx.Base)
		}
		switch {
		case out.Verdict == record.Pass && len(out.Split) > 0 && step == Analyze:
			return out.Split, nil
		case out.Verdict == record.Pass && !out.Conflict:
			if err := cfg.Home.StepDone(cfg.Request, id, step, withBy(out.Detail)); err != nil {
				return nil, err
			}
			state.done[step] = true
			switch step {
			case Analyze:
				files = stringsOf(out.Detail["files"])
				if state.hasSizeCap {
					ctx.Resume = ""
					state.hasSizeCap = false
				}
			case Engineer:
				ctx.Resume = ""
				state.hasSizeCap = false
			case review:
				r.queue.add(1)
				queued = true
			case Merge:
				r.queue.add(-1)
				queued = false
				if holding {
					r.locks.release(id)
					holding = false
				}
			}
		case out.Verdict == record.Blocked:
			nextIdx, err := r.blockedStep(&ctx, &state, step, out, &queued, &holding)
			if err != nil {
				return nil, err
			}
			i = nextIdx
		default:
			nextIdx, err := r.handleSendBack(&ctx, &state, step, out, &queued, &holding)
			if err != nil {
				return nil, err
			}
			i = nextIdx
		}
	}
	_, err := cfg.Home.Append(cfg.Request, record.Event{Lane: id, Type: record.EvLaneDone})
	return nil, err
}

func isSizeCap(step string, out Outcome) bool {
	return step == Engineer && slices.ContainsFunc(out.Findings, func(f record.Finding) bool { return f.Rule == "diff-cap" })
}

func route(rules strategist.Rules, step string, out Outcome) (to, kind string) {
	if out.Conflict || out.FixByEngineer {
		return Engineer, "fix-attempt"
	}
	if isSizeCap(step, out) {
		return Analyze, "retry-token"
	}
	if step == QA && OnlyUnpredictedScreens(out.Findings) {
		return Analyze, "retry-token"
	}
	if step == Engineer && len(out.Findings) > 0 && !slices.ContainsFunc(out.Findings, func(f record.Finding) bool { return f.Rule != "turn-cap" }) {
		return Engineer, "fix-attempt"
	}
	if r, ok := rules.Match(step, record.Blocking); ok && r.Route == strategist.ToEngineer {
		return Engineer, "fix-attempt"
	}
	return Analyze, "retry-token"
}

func OnlyUnpredictedScreens(fs []record.Finding) bool {
	return len(fs) > 0 && !slices.ContainsFunc(fs, func(f record.Finding) bool { return f.Rule != "ui-unpredicted" })
}

func withBy(detail map[string]any) map[string]any {
	out := map[string]any{"by": "orchestrator"}
	maps.Copy(out, detail)
	return out
}

func summary(fs []record.Finding, fallback string) string {
	if len(fs) == 0 {
		return fallback
	}
	var b strings.Builder
	for _, f := range fs {
		fmt.Fprintf(&b, "- [%s] %s", f.Severity, f.Message)
		if f.Path != "" {
			fmt.Fprintf(&b, " (%s:%d)", f.Path, f.Line)
		}
		b.WriteString("\n")
	}
	return b.String()
}

const answeredByFactory = "factory"

const AnswerForYou = "No person is answering questions on this project, so the factory answers: keep what already works, " +
	"follow the spec's own words, and where the spec says nothing take the smallest change that makes its scenarios pass. " +
	"Say in your report which option you took and why."

func couldNotRun(out Outcome, err error) bool {
	return err != nil || (out.Verdict == record.Blocked && out.Question == "" && !out.Parked)
}

func couldNotRunReason(out Outcome, err error) string {
	if err != nil {
		return err.Error()
	}
	return summary(out.Findings, "the step could not run")
}

func answerForYou(cfg Config, lane, step string, out Outcome) error {
	if _, err := cfg.Home.WriteDecision(record.Decision{Request: cfg.Request, Lane: lane, Kind: "answered-for-you", Question: out.Question,
		Choice: "Left to the " + out.Asker + ": keep what works and follow the spec's words", By: "factory:orchestrator", DecidedForYou: true, Changeable: true,
		Reason: "The project's autonomy level makes the factory answer a part's first questions instead of asking a person."}); err != nil {
		return err
	}
	_, err := cfg.Home.Append(cfg.Request, record.Event{Lane: lane, Step: step, Type: record.EvAnswer, Detail: map[string]any{"text": AnswerForYou, "by": answeredByFactory}})
	return err
}

func autoResolveTechnical(cfg Config, lane, step string, out Outcome) (string, error) {
	rec := strings.TrimSpace(out.Recommended)
	choice := "Left to the " + out.Asker + ": keep what works and follow the spec's words"
	reply := AnswerForYou
	if rec != "" {
		choice = rec
		reply = "Auto-resolved technical question: proceed with the recommended option: " + rec + ". Record what you chose and why in your report."
	}
	if _, err := cfg.Home.WriteDecision(record.Decision{
		Request: cfg.Request, Lane: lane, Kind: "auto-resolved-technical", Question: out.Question,
		Choice: choice, By: "factory:orchestrator", DecidedForYou: true, Changeable: true,
		Reason: "Auto-resolve technical questions is enabled; took the recommended technical path without pausing the run.",
	}); err != nil {
		return "", err
	}
	if _, err := cfg.Home.Append(cfg.Request, record.Event{Lane: lane, Step: step, Type: record.EvAnswer, Detail: map[string]any{"text": reply, "by": answeredByFactory}}); err != nil {
		return "", err
	}
	return reply, nil
}

func blocked(cfg Config, lane, step, reason string) error {
	return blockedWith(cfg, lane, step, reason, nil)
}

func blockedWith(cfg Config, lane, step, reason string, extra map[string]any) error {
	detail := map[string]any{"reason": reason}
	maps.Copy(detail, extra)
	if _, aerr := cfg.Home.Append(cfg.Request, record.Event{Lane: lane, Step: step, Type: record.EvRequestBlocked, Detail: detail}); aerr != nil {
		return fmt.Errorf("%w at %s %s: %s (record blocked event: %w)", ErrBlocked, lane, step, reason, aerr)
	}
	return fmt.Errorf("%w at %s %s: %s", ErrBlocked, lane, step, reason)
}

func Tasks(h record.Home, req string) ([]strategist.Task, error) {
	events, err := h.Events(req)
	if err != nil {
		return nil, err
	}
	return tasksFrom(events)
}

func tasksFrom(events []record.Event) ([]strategist.Task, error) {
	superseded := map[string]bool{}
	for _, e := range events {
		if e.Type == EvLaneSuperseded && e.Lane != "" {
			superseded[e.Lane] = true
		}
	}
	var tasks []strategist.Task
	for _, e := range events {
		if e.Type != EvTaskAdded || superseded[e.Lane] {
			continue
		}
		t, err := taskFrom(e.Detail)
		if err != nil {
			return nil, err
		}
		if i := slices.IndexFunc(tasks, func(p strategist.Task) bool { return p.ID == t.Parent }); i >= 0 {
			j := i + 1
			for j < len(tasks) && tasks[j].Parent == t.Parent {
				j++
			}
			tasks = slices.Insert(tasks, j, t)
			continue
		}
		tasks = append(tasks, t)
	}
	return tasks, nil
}

func NextTaskNumber(h record.Home, req string) (int, error) {
	events, err := h.Events(req)
	if err != nil {
		return 0, err
	}
	return nextTaskNumberFrom(events), nil
}

func nextTaskNumberFrom(events []record.Event) int {
	maxN := 0
	for _, e := range events {
		if e.Type != EvTaskAdded {
			continue
		}
		id := strings.TrimSpace(e.Lane)
		if strings.HasPrefix(id, "t") {
			rest := id[1:]
			if cut, _, ok := strings.Cut(rest, "-"); ok {
				rest = cut
			}
			if n, err := strconv.Atoi(rest); err == nil && n > maxN {
				maxN = n
			}
		}
	}
	return maxN + 1
}

func SupersedeLanes(h record.Home, req string, lanes []string, reason, by string) error {
	for _, lane := range lanes {
		detail := map[string]any{"reason": reason}
		if by != "" {
			detail["by"] = by
		}
		if _, err := h.Append(req, record.Event{Lane: lane, Type: EvLaneSuperseded, Detail: detail}); err != nil {
			return err
		}
	}
	return nil
}

func AppendTasks(h record.Home, req string, tasks []strategist.Task) error {
	if len(tasks) == 0 {
		return errors.New("the request has no tasks: the Strategist routed nothing")
	}
	for _, t := range tasks {
		if _, err := h.Append(req, record.Event{Lane: t.ID, Type: EvTaskAdded, Detail: taskDetail(t)}); err != nil {
			return err
		}
	}
	return nil
}

func QueueTasks(h record.Home, req string, tasks []strategist.Task) error {
	existing, err := Tasks(h, req)
	if err != nil {
		return err
	}
	if len(existing) > 0 {
		return nil
	}
	return AppendTasks(h, req, tasks)
}

func taskList(cfg Config) ([]strategist.Task, error) {
	if err := QueueTasks(cfg.Home, cfg.Request, cfg.Tasks); err != nil {
		return nil, err
	}
	return Tasks(cfg.Home, cfg.Request)
}

func taskDetail(t strategist.Task) map[string]any {
	d := map[string]any{"id": t.ID, "type": t.Type, "severity": t.Severity, "title": t.Title, "capabilities": t.Capabilities,
		"criteria": t.Criteria, "depends_on": t.DependsOn, "parent": t.Parent}
	if t.Notes != "" {
		d["notes"] = t.Notes
	}
	if t.Sprint > 0 {
		d["sprint"] = t.Sprint
	}
	return d
}

func hasDeferredSprintTasks(cfg Config, tasks []strategist.Task) (bool, error) {
	for _, t := range tasks {
		if t.Sprint <= cfg.MaxSprint {
			continue
		}
		st, err := laneState(cfg.Home, cfg.Request, t.ID)
		if err != nil {
			return false, err
		}
		if !st.isFinished {
			return true, nil
		}
	}
	return false, nil
}

func stringsOf(v any) []string {
	var out []string
	switch v := v.(type) {
	case []any:
		for _, s := range v {
			if str, ok := s.(string); ok {
				out = append(out, str)
			}
		}
	case []string:
		out = v
	}
	return out
}

func taskFrom(d map[string]any) (strategist.Task, error) {
	t := strategist.Task{Capabilities: stringsOf(d["capabilities"]), Criteria: stringsOf(d["criteria"]), DependsOn: stringsOf(d["depends_on"])}
	t.ID, _ = d["id"].(string)
	t.Type, _ = d["type"].(string)
	t.Severity, _ = d["severity"].(string)
	t.Title, _ = d["title"].(string)
	t.Parent, _ = d["parent"].(string)
	t.Notes, _ = d["notes"].(string)
	switch v := d["sprint"].(type) {
	case float64:
		t.Sprint = int(v)
	case int:
		t.Sprint = v
	}
	if t.ID == "" {
		return t, errors.New("a task-added event has no task id")
	}
	return t, nil
}

func taskIDs(ts []strategist.Task) []string {
	ids := make([]string, len(ts))
	for i, t := range ts {
		ids[i] = t.ID
	}
	return ids
}

type lane struct {
	done              map[string]bool
	fixes             int
	answers           int
	hashes            map[string]int
	resume            string
	shouldSyncStaging bool
	hasSizeCap        bool
	isFinished        bool
	isPaused          bool
	waitsOn           string
	files             []string
}

func laneState(h record.Home, req, id string) (lane, error) {
	events, err := h.Events(req)
	if err != nil {
		return lane{}, err
	}
	return laneStateFrom(events, FlowOf(events), id), nil
}

func laneStateFrom(events []record.Event, flow Flow, id string) lane {
	st := lane{done: map[string]bool{}, hashes: map[string]int{}}
	for i, e := range events {
		if e.Lane != id {
			continue
		}
		switch e.Type {
		case record.EvStepDone:
			if e.Detail["by"] != "orchestrator" {
				continue
			}
			st.done[e.Step] = true
			switch e.Step {
			case Engineer:
				st.resume = ""
				st.shouldSyncStaging = false
				st.hasSizeCap = false
			case Analyze:
				st.files = stringsOf(e.Detail["files"])
				if st.hasSizeCap {
					st.resume = ""
					st.hasSizeCap = false
				}
			}
		case EvSendBack:
			if e.Detail["kind"] == "fix-attempt" {
				st.fixes++
			} else if hash, _ := e.Detail["hash"].(string); hash != "" {
				st.hashes[hash]++
			}
			st.resume, _ = e.Detail["resume"].(string)
			st.shouldSyncStaging, _ = e.Detail["sync_staging"].(bool)
			st.hasSizeCap, _ = e.Detail["size_cap"].(bool)
			to := flow.SendBackTarget(e)
			for _, s := range flow.Steps[flow.Index(to):] {
				delete(st.done, s)
			}
		case record.EvAnswer:
			text, _ := e.Detail["text"].(string)
			if e.Detail["by"] == answeredByFactory {
				st.answers++
			} else {
				text = st.hearPerson(flow, events[:i], id, text)
				if st.isPaused {
					st.isPaused, st.fixes, st.hashes = false, 0, map[string]int{}
				}
			}
			st.resume = strings.TrimSpace(st.resume + "\n\n" + text)
		case record.EvLaneDone, EvLaneSplit, EvLaneSuperseded:
			st.isFinished = true
		case record.EvProblem:
			if waits, isWait := DependencyWait(e); isWait {
				st.waitsOn = waits
				continue
			}
			st.isPaused = true
		}
	}
	return st
}

func DependencyWait(e record.Event) (string, bool) {
	if w, ok := e.Detail["waits_on"].(string); ok {
		return w, true
	}
	reason, _ := e.Detail["reason"].(string)
	if w, ok := strings.CutPrefix(reason, "it depends on "); ok {
		w, _, _ = strings.Cut(w, ", which is paused")
		return w, true
	}
	return "", false
}

func Answer(h record.Home, req, text, by string) error {
	return AnswerLane(h, req, "", text, by)
}

func AnswerLane(h record.Home, req, targetLane, text, by string) error {
	events, err := h.Events(req)
	if err != nil {
		return err
	}
	lane := strings.TrimSpace(targetLane)
	if lane == "" {
		sentBack := ""
		for _, e := range events {
			switch e.Type {
			case record.EvRequestBlocked, record.EvQuestion:
				if e.Lane != "" {
					lane = e.Lane
				}
			case record.EvProblem:
				if _, isWait := DependencyWait(e); !isWait && e.Lane != "" {
					lane = e.Lane
				}
			case EvSendBack:
				sentBack = e.Lane
			case record.EvLaneDone, EvLaneSplit, EvLaneSuperseded:
				if e.Lane == sentBack {
					sentBack = ""
				}
				if e.Lane == lane && e.Type == EvLaneSuperseded {
					lane = ""
				}
			}
		}
		if lane == "" {
			lane = sentBack
		}
	}
	if lane == "" {
		return errors.New("the request has no open question and no lane waiting on a fix")
	}
	detail := map[string]any{"text": text}
	if by != "" {
		detail["by"] = by
	}
	_, err = h.Append(req, record.Event{Lane: lane, Step: Engineer, Type: record.EvAnswer, Detail: detail})
	return err
}

func openLane(cfg Config, task strategist.Task) (Ctx, error) {
	id := task.ID
	branch := "t12/" + cfg.Request + "/" + id
	wt := filepath.Join(cfg.Home.Dir, "worktrees", cfg.Request+"@"+id)
	ctx := Ctx{Home: cfg.Home, Request: cfg.Request, Lane: id, Task: task, Repo: cfg.Repo, Staging: cfg.Staging, Branch: branch, Worktree: wt}
	events, err := cfg.Home.Events(cfg.Request)
	if err != nil {
		return ctx, err
	}
	for _, e := range events {
		if e.Type == EvLaneOpen && e.Lane == id {
			ctx.Base, _ = e.Detail["base"].(string)
		}
	}
	if ctx.Base != "" {
		if _, err := os.Stat(wt); err != nil {
			if err := restoreLaneWorktree(cfg.Repo, wt, branch, ctx.Base); err != nil {
				return ctx, fmt.Errorf("lane %s worktree %s is gone and could not be restored: %w", id, wt, err)
			}
		}
		ctx.Base = gitio.AdvanceBase(cfg.Repo, branch, cfg.Staging, ctx.Base)
		return ctx, nil
	}
	base, err := gitio.Run(cfg.Repo, "rev-parse", cfg.Staging)
	if err != nil {
		return ctx, fmt.Errorf("no %s branch in %s: %w", cfg.Staging, cfg.Repo, err)
	}
	if err := gitio.Exec.RemoveWorktreeForce(cfg.Repo, wt); err != nil {
		return ctx, err
	}
	if gitio.Exec.BranchExists(cfg.Repo, branch) {
		if err := gitio.Exec.DeleteBranch(cfg.Repo, branch); err != nil {
			return ctx, err
		}
	}
	if err := os.MkdirAll(filepath.Dir(wt), 0o700); err != nil {
		return ctx, err
	}
	if err := gitio.Exec.AddWorktree(cfg.Repo, wt, branch, base); err != nil {
		return ctx, err
	}
	ctx.Base = base
	_, err = cfg.Home.Append(cfg.Request, record.Event{Lane: id, Type: EvLaneOpen, Detail: map[string]any{
		"base": base, "branch": branch, "worktree": wt, "task": id,
	}})
	return ctx, err
}

func restoreLaneWorktree(repo, wt, branch, base string) error {
	_, _ = gitio.Run(repo, "worktree", "prune")
	if !gitio.Exec.BranchExists(repo, branch) {
		from := base
		if _, err := gitio.Run(repo, "rev-parse", "--verify", "refs/remotes/origin/"+branch); err == nil {
			from = "refs/remotes/origin/" + branch
		}
		if _, err := gitio.Run(repo, "branch", branch, from); err != nil {
			return err
		}
	}
	if err := os.MkdirAll(filepath.Dir(wt), 0o700); err != nil {
		return err
	}
	_, err := gitio.Run(repo, "worktree", "add", wt, branch)
	return err
}
