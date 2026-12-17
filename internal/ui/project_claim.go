package ui

import (
	"fmt"
	"strings"

	"github.com/cone-labs/turbo-12f/internal/access"
	"github.com/cone-labs/turbo-12f/internal/record"
)

func (s *Server) claimNewProject(u access.User, name, team string) error {
	if _, err := s.Access.ClaimProject(u, name, team); err != nil {
		return err
	}
	return nil
}

func (s *Server) refuseTakenName(st access.State, u access.User, name string) error {
	if st.RoleIn(u, name) != "" {
		return nil
	}
	if _, taken, err := s.Home.FindProjectByName(name); err == nil && taken {
		return forbid(fmt.Sprintf("a project called %s already exists; choose another name", name))
	}
	return nil
}

func (s *Server) freeProjectName(name string) string {
	if name == "" {
		return name
	}
	if _, taken, _ := s.Home.FindProjectByName(name); !taken {
		return name
	}
	stem := strings.TrimRight(name[:min(len(name), 36)], "-")
	for i := 2; ; i++ {
		candidate := fmt.Sprintf("%s-%d", stem, i)
		if _, taken, _ := s.Home.FindProjectByName(candidate); !taken && !record.ReservedProjectNames[candidate] {
			return candidate
		}
	}
}
