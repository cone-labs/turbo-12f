package rolecontext

import (
	"github.com/huyle-gradion/turbo-12f/internal/record"
	"github.com/huyle-gradion/turbo-12f/internal/spec"
)

type SeedMessage struct {
	From      string
	Text      string
	Turn      int
	Questions []Question
	Trace     *Trace
}

type SeedConfirmation struct {
	Acceptor         string
	Commit           string
	Decision         string
	CatalogueVersion int
	ChangeID         string
}

type SeedProject struct {
	Name          string
	Type          string
	Dir           string
	Repository    string
	DefaultBranch string
	StagingBranch string
	Stack         string
	Summary       string
}

type SeedInput struct {
	ProjectType string
	Turns       int
	ChangeID    string
	MustHaves   spec.MustHaves
	Questions   []Question
	Messages    []SeedMessage
	Draft       *spec.Change
	MockUI      *MockUISpec
	MockRev     int
	Confirmed   *SeedConfirmation
	Project     *SeedProject
}

func SeedState(home record.Home, req string, in SeedInput) error {
	msgs := make([]message, len(in.Messages))
	for i, m := range in.Messages {
		msgs[i] = message{
			From:      m.From,
			Text:      m.Text,
			Turn:      m.Turn,
			Questions: m.Questions,
			Trace:     m.Trace,
		}
	}
	st := &state{
		Version:          1,
		ProjectType:      in.ProjectType,
		TypeGiven:        true,
		CatalogueVersion: 1,
		Turns:            in.Turns,
		Pending:          false,
		ChangeID:         in.ChangeID,
		MustHaves:        in.MustHaves,
		Questions:        in.Questions,
		Messages:         msgs,
		Draft:            in.Draft,
		MockUI:           in.MockUI,
		MockRev:          in.MockRev,
	}
	if in.Confirmed != nil {
		st.Confirmed = &confirmation{
			Acceptor:         in.Confirmed.Acceptor,
			Commit:           in.Confirmed.Commit,
			Decision:         in.Confirmed.Decision,
			CatalogueVersion: in.Confirmed.CatalogueVersion,
			ChangeID:         in.Confirmed.ChangeID,
		}
	}
	if in.Project != nil {
		st.Project = &projectContext{
			Name:          in.Project.Name,
			Type:          in.Project.Type,
			Dir:           in.Project.Dir,
			Repository:    in.Project.Repository,
			DefaultBranch: in.Project.DefaultBranch,
			StagingBranch: in.Project.StagingBranch,
			Stack:         in.Project.Stack,
			Changes:       []string{},
			IDs:           []string{},
			Summary:       in.Project.Summary,
		}
	}
	return saveState(home, req, st)
}
