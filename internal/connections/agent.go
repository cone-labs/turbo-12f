package connections

import "github.com/huyle-gradion/turbo-12f/internal/project"

func (c Credentials) AgentFor(rm project.RoleModel) project.RoleModel {
	if c.NeedHarness(rm.Harness) == nil {
		return rm
	}
	switch {
	case c.Has(Agy):
		return project.NormalizeRoleModel(project.RoleModel{Harness: Agy})
	case c.Has(Omp):
		model := "anthropic/claude-sonnet-5-5"
		if c.Get(Omp, FieldAnthropicKey) == "" && c.Get(Omp, FieldAuthJSON) == "" && c.Get(Omp, FieldOpenAIKey) != "" {
			model = "openai/gpt-5"
		}
		return project.NormalizeRoleModel(project.RoleModel{Harness: Omp, Model: model})
	}
	return rm
}
