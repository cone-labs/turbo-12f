package rolecontext

import (
	"context"
	"log/slog"

	"github.com/huyle-gradion/turbo-12f/internal/record"
	"github.com/huyle-gradion/turbo-12f/internal/rules"
)

func rulesBrief(home record.Home, st *state, events []record.Event) string {
	ctx := context.Background()
	var rs []rules.Rule
	var err error
	if st.Project != nil && st.Project.Name != "" {
		rs, err = rules.ForProject(ctx, home.DB, st.Project.Name)
	} else {
		team := ""
		for _, e := range events {
			if e.Type == record.EvRequestOpened {
				team, _ = e.Detail["team"].(string)
				break
			}
		}
		if team != "" && home.DB != nil {
			rs, err = rules.Active(ctx, home.DB, "", team)
		}
	}
	if err != nil {
		slog.Warn("context: could not read team and project rules", "error", err)
		return ""
	}
	if len(rs) == 0 {
		return ""
	}
	return "\n" + rules.Brief(rs)
}
