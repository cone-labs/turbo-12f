package ui

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/cone-labs/turbo-12f/internal/access"
	"github.com/cone-labs/turbo-12f/internal/db"
	"github.com/cone-labs/turbo-12f/internal/rollup"
)

type reportPage struct {
	pageBase
	rollup.Report
}

func (s *Server) reportPage(w http.ResponseWriter, r *http.Request, v viewer) {
	a, ok := s.requestOf(w, r, v)
	if !ok {
		return
	}
	report, err := rollup.ReportOf(s.Home, a.ID, detailed(r))
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, reportPage{pageBase: s.baseOf(a, r), Report: report})
}

type acceptanceRow struct {
	Lane   string   `json:"lane"`
	Task   string   `json:"task"`
	ID     string   `json:"id"`
	Name   string   `json:"name"`
	Tier   string   `json:"tier"`
	Test   string   `json:"test"`
	Code   []string `json:"code"`
	Result string   `json:"result"`
}

type acceptancePage struct {
	pageBase
	Rows []acceptanceRow `json:"rows"`
}

func (s *Server) acceptancePage(w http.ResponseWriter, r *http.Request, v viewer) {
	a, ok := s.requestOf(w, r, v)
	if !ok {
		return
	}
	rows, err := rollup.Acceptance(s.Home, a.ID)
	if err != nil {
		s.fail(w, err)
		return
	}
	page := acceptancePage{pageBase: s.baseOf(a, r), Rows: make([]acceptanceRow, 0, len(rows))}
	for _, row := range rows {
		page.Rows = append(page.Rows, acceptanceRow{Lane: row.Lane, Task: row.Task, ID: row.ID, Name: row.Name, Tier: row.Tier,
			Test: row.Test, Code: nonNil(row.Code), Result: row.Result})
	}
	writeJSON(w, http.StatusOK, page)
}

type tracePage struct {
	pageBase
	Lanes  []rollup.LaneDigest `json:"lanes"`
	Events []rollup.EventRow   `json:"events"`
}

func (s *Server) tracePage(w http.ResponseWriter, r *http.Request, v viewer) {
	a, ok := s.requestOf(w, r, v)
	if !ok {
		return
	}
	lanes, events, err := rollup.TraceOf(s.Home, a.ID, r.URL.Query().Get("lane"), traceEvents)
	if err != nil {
		s.fail(w, err)
		return
	}
	page := tracePage{pageBase: s.baseOf(a, r), Lanes: lanes, Events: events}
	if !page.Detailed {
		for i := range page.Lanes {
			for j := range page.Lanes[i].Steps {
				st := &page.Lanes[i].Steps[j]
				st.Findings, st.Done, st.NotDone, st.Did, st.Next = []rollup.FindingRow{}, []string{}, []string{}, "", ""
			}
		}
		page.Events = []rollup.EventRow{}
	}
	writeJSON(w, http.StatusOK, page)
}

type qualityPage struct {
	pageBase
	rollup.QualityDetail
}

func (s *Server) qualityPage(w http.ResponseWriter, r *http.Request, v viewer) {
	a, ok := s.requestOf(w, r, v)
	if !ok {
		return
	}
	if a.Role == access.TeamClient {
		deny(w, http.StatusForbidden, teamOnlyMessage)
		return
	}
	q, err := rollup.QualityDetailOf(s.Home, a.ID)
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, qualityPage{pageBase: s.baseOf(a, r), QualityDetail: q})
}

type databaseUsage struct {
	TodayBytes      int64  `json:"todayBytes"`
	MonthBytes      int64  `json:"monthBytes"`
	MonthLimitBytes int64  `json:"monthLimitBytes"`
	TodayCalls      int64  `json:"todayCalls"`
	Source          string `json:"source"`
	Level           string `json:"level"`
}

type scorecardPage struct {
	Days     int            `json:"days"`
	Detailed bool           `json:"detailed"`
	Database *databaseUsage `json:"database,omitempty"`
	rollup.ScoreData
}

func (s *Server) scorecardPage(w http.ResponseWriter, r *http.Request, v viewer) {
	days := 30
	if d := r.URL.Query().Get("days"); d != "" {
		if _, err := fmt.Sscanf(d, "%d", &days); err != nil || days < 1 || days > 365 {
			days = 30
		}
	}
	st, err := s.Access.Read()
	if err != nil {
		s.fail(w, err)
		return
	}
	entries, err := s.homeEntries()
	if err != nil {
		s.fail(w, err)
		return
	}
	connected, err := s.Home.ConnectedProjects()
	if err != nil {
		s.fail(w, err)
		return
	}
	visMap, err := s.Access.AllProjectVisibilities()
	if err != nil {
		s.fail(w, err)
		return
	}
	inv := s.buildProjectInventory(entries, connected)
	idsSet := make(map[string]bool, len(entries))
	for _, e := range entries {
		project := inv.entryProject[e.id]
		if st.CanSeeConversation(v.User, project, e.meta.Team, e.opener, e.state, visMap[project]) {
			idsSet[e.id] = true
		}
	}
	sc, err := rollup.ScoreDataFor(s.Home, time.Duration(days)*24*time.Hour, time.Now(), idsSet)
	if err != nil {
		s.fail(w, err)
		return
	}
	sc.Proposals = []rollup.ProposalRow{}
	sc.ProposalErrors = []string{}
	page := scorecardPage{Days: days, Detailed: detailed(r), ScoreData: sc}
	if v.User.Operator {
		page.Database = s.readDatabaseUsage()
	}
	writeJSON(w, http.StatusOK, page)
}

func (s *Server) readDatabaseUsage() *databaseUsage {
	now := time.Now()
	var api *db.NeonAPI
	if a, ok := db.NeonAPIFromEnv(); ok {
		api = &a
	}
	t, ok, err := db.MonthlyTransfer(context.Background(), s.Home.DB, now, api)
	if err != nil {
		if s.Log != nil {
			fmt.Fprintf(s.Log, "t12 ui: database usage: %v\n", err)
		}
		return nil
	}
	if !ok {
		return nil
	}
	out := &databaseUsage{MonthBytes: t.MonthBytes, MonthLimitBytes: t.LimitBytes, Source: t.Source, Level: t.Level()}
	if u, known, err := db.ReadUsage(context.Background(), s.Home.DB, now); err == nil && known {
		out.TodayBytes, out.TodayCalls = u.TodayBytes, u.TodayCalls
	}
	return out
}
