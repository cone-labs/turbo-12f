package cloudstate

type Action string

const (
	ActionAsk            Action = "ask"
	ActionAnswer         Action = "answer"
	ActionExplain        Action = "explain"
	ActionIssues         Action = "issues"
	ActionInitProject    Action = "init-project"
	ActionConnect        Action = "connect"
	ActionConfirm        Action = "confirm"
	ActionRun            Action = "run"
	ActionReplan         Action = "replan"
	ActionPollDecisions  Action = "poll-decisions"
	ActionProgressReport Action = "progress-report"
	ActionReleaseMerge   Action = "release-merge"
	ActionTryPublish     Action = "try-publish"
	ActionConfigSet      Action = "config-set"
	ActionConfigDecide   Action = "config-decide"
)

var AllActions = []Action{
	ActionAsk, ActionAnswer, ActionExplain, ActionIssues, ActionInitProject, ActionConnect, ActionConfirm,
	ActionRun, ActionReplan, ActionPollDecisions, ActionProgressReport, ActionReleaseMerge, ActionTryPublish,
	ActionConfigSet, ActionConfigDecide,
}

func ProjectSlot(name string) string { return "p:" + name }

func RunSlot(requestID string) string { return "run-" + requestID }

type DispatchRequest struct {
	Slot    string
	Request string
	Action  Action
	Project string
	Repo    string
	Actor   string
	Args    map[string]string
}
