package access

import "strconv"

// What a decision says about the person if they agree with it. A "wrong call" says the opposite. The table is the one
// place that turns a tap on the Observer's decision into evidence about how the person leans.
var verdictMeaning = map[string][]effect{
	"allow":         {{"risk", 0.8}},
	"deny":          {{"risk", -0.8}},
	"answer":        {{"autonomy", 0.6}},
	"decide-for-me": {{"autonomy", 0.6}},
	"confirm":       {{"autonomy", 0.5}},
	"wait":          {{"autonomy", -0.6}},
	"approve":       {{"pace", 0.6}, {"detail", -0.5}},
	"send-back":     {{"detail", 0.6}, {"pace", -0.5}},
	"retry":         {{"pace", 0.3}},
	"build":         {{"pace", 0.3}},
	"signoff":       {{"risk", 0.5}, {"pace", 0.5}},
	"release":       {{"risk", 0.5}, {"pace", 0.5}},
	"hold":          {{"risk", -0.6}, {"pace", -0.4}},
}

const (
	rightWeight = 0.4
	wrongWeight = 1.5
)

// VerdictSignals reads a tap on the Observer's decision number id, which chose action: the right call, or not me.
func VerdictSignals(action string, right bool, id int64) []Signal {
	var out []Signal
	for _, e := range verdictMeaning[action] {
		v, w, note := e.value, rightWeight, "You said \u201cright call\u201d to: "+action
		if !right {
			v, w, note = -v, wrongWeight, "You said \u201cnot me\u201d to: "+action
		}
		out = append(out, Signal{Key: "verdict:" + strconv.FormatInt(id, 10) + ":" + e.axis, Axis: e.axis, Value: v, Weight: w, Source: SourceVerdict, Note: note})
	}
	return out
}
