package orchestrator

import (
	"slices"
	"strings"

	"github.com/huyle-gradion/turbo-12f/internal/record"
)

const TryAgainText = "Try again."

func stopBeforeAnswer(before []record.Event, lane string) (record.Event, bool) {
	var stop record.Event
	stopped := false
	for _, e := range slices.Backward(before) {
		if e.Lane != lane {
			continue
		}
		switch e.Type {
		case record.EvRequestBlocked:
			if !stopped {
				stop, stopped = e, true
			}
		case record.EvProblem:
			_, isWait := DependencyWait(e)
			if isWait {
				if !stopped {
					return record.Event{}, false
				}
				continue
			}
			if !stopped {
				stop, stopped = e, true
			}
		case record.EvQuestion:
			return record.Event{}, false
		case record.EvAnswer, record.EvStepDone, EvSendBack:
			return stop, stopped
		}
	}
	return stop, stopped
}

func stopContext(e record.Event) string {
	findings, _ := e.Detail["findings"].(string)
	reason, _ := e.Detail["reason"].(string)
	findings = strings.TrimSpace(findings)
	reason = strings.TrimSpace(reason)
	var body string
	switch {
	case reason == "":
		body = findings
	case findings == "":
		body = reason
	case strings.Contains(reason, findings):
		body = reason
	case strings.Contains(findings, reason):
		body = findings
	default:
		body = reason + "\n" + findings
	}
	if body == "" {
		return ""
	}
	if e.Step != "" {
		return "Why the lane stopped (" + e.Step + "):\n" + body
	}
	return "Why the lane stopped:\n" + body
}

func (st *lane) hearPerson(flow Flow, before []record.Event, id, text string) string {
	stopEv, stopped := stopBeforeAnswer(before, id)
	note := strings.TrimSpace(text)
	if note == "" || note == TryAgainText || !stopped {
		return "A person answered your question: " + text
	}
	if from := flow.Index(Engineer); from >= 0 && st.done[Engineer] {
		for _, s := range flow.Steps[from:] {
			delete(st.done, s)
		}
	}
	instruction := "A person looked at why the lane stopped and left this note on how to fix it. Follow it:\n" + note
	if ctx := stopContext(stopEv); ctx != "" {
		return ctx + "\n\n" + instruction
	}
	return instruction
}
