package project

import "slices"

const (
	AutonomyReview  = "review"
	AutonomyDefault = "default"
	AutonomyAuto    = "auto"
	AutonomyTurbo   = "turbo"

	AutoResolveInherit = "inherit"
	AutoResolveOn      = "on"
	AutoResolveOff     = "off"

	DefaultAutoResolveCap = 3
)

var AutonomyLevels = []string{AutonomyReview, AutonomyDefault, AutonomyAuto, AutonomyTurbo}
var AutoResolveModes = []string{AutoResolveInherit, AutoResolveOn, AutoResolveOff}

type AutonomyPrefs struct {
	Level                string `json:"level"`
	AutoResolveTechnical string `json:"auto_resolve_technical,omitempty"`
}

type Autonomy struct {
	Level                string
	FixAttempts          int
	RetryTokens          int
	StepRetries          int
	AnswerQuestions      int
	AutoResolveTechnical bool
	AutoResolveCap       int
	PartsWait            bool
	MatchesWait          bool
}

func (a Autonomy) Waits(rule string) bool {
	if rule == diffCapWaiverRule {
		return a.Level != AutonomyTurbo
	}
	return a.MatchesWait || (a.Level == AutonomyTurbo && rule == dataLossRule)
}

const (
	dataLossRule      = "data-loss"
	diffCapWaiverRule = "diff-cap-waiver"
)

type autonomyLevel struct {
	fixAttempts, retryTokens, stepRetries, answers int
	hasPartsWait, hasMatchesWait                   bool
}

var autonomyLevels = map[string]autonomyLevel{
	AutonomyReview:  {hasPartsWait: true, hasMatchesWait: true},
	AutonomyDefault: {hasMatchesWait: true},
	AutonomyAuto:    {fixAttempts: 4, retryTokens: 3, stepRetries: 2, answers: 1, hasMatchesWait: true},
	AutonomyTurbo:   {fixAttempts: 5, retryTokens: 5, stepRetries: 4, answers: 3},
}

const AutonomyEnv = "T12_AUTONOMY"

func (p Preferences) ResolveAutonomy(override string) Autonomy {
	return p.ResolveAutonomyWithTeam(override, true)
}

func (p Preferences) ResolveAutonomyWithTeam(override string, teamAutoResolve bool) Autonomy {
	level := p.Autonomy.Level
	if slices.Contains(AutonomyLevels, override) {
		level = override
	}
	if !slices.Contains(AutonomyLevels, level) {
		level = AutonomyDefault
	}
	l := autonomyLevels[level]
	autoResolve := false
	autoResolveCap := 0
	if level != AutonomyReview {
		switch p.Autonomy.AutoResolveTechnical {
		case AutoResolveOn:
			autoResolve = true
		case AutoResolveOff:
			autoResolve = false
		default:
			autoResolve = teamAutoResolve
		}
		if autoResolve {
			autoResolveCap = max(DefaultAutoResolveCap, l.answers)
		}
	}
	answers := l.answers
	if !autoResolve {
		answers = 0
	}
	return Autonomy{
		Level:                level,
		FixAttempts:          max(p.Budgets.FixAttemptsPerLane, l.fixAttempts),
		RetryTokens:          max(p.Budgets.RetryTokensPerTask, l.retryTokens),
		StepRetries:          l.stepRetries,
		AnswerQuestions:      answers,
		AutoResolveTechnical: autoResolve,
		AutoResolveCap:       autoResolveCap,
		PartsWait:            l.hasPartsWait,
		MatchesWait:          l.hasPartsWait || (l.hasMatchesWait && p.MergePolicy.Mode != "auto"),
	}
}
