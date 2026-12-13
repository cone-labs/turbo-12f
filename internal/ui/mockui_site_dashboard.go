package ui

import rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"

const (
	dashPlannerToday    = "dash-ot-today"
	dashPlannerUpcoming = "dash-ot-upcoming"
	dashPlannerAnytime  = "dash-ot-anytime"
	dashPlannerInbox    = "dash-ot-inbox"
	dashPlannerBoard    = "dash-ot-board"
	dashPlannerProject  = "dash-ot-list"
	dashPlannerWeek     = "dash-ot-week"
	dashPlannerMonth    = "dash-ot-month"
	dashPlannerViews    = "dash-ot-views"

	dashPhoneToday    = "dash-ot-today-m"
	dashPhoneUpcoming = "dash-ot-upcoming-m"
	dashPhoneAnytime  = "dash-ot-anytime-m"
	dashPhoneInbox    = "dash-ot-inbox-m"
	dashPhoneDay      = "dash-ot-day-m"
	dashPhoneViews    = "dash-ot-views-m"

	dashNeonProjects = "dash-nn-projects"
	dashNeonProject  = "dash-nn-project"
	dashNeonBranches = "dash-nn-branches"
	dashNeonSettings = "dash-nn-settings"

	dashVercelOverview    = "dash-vc-overview"
	dashVercelDeployments = "dash-vc-deployments"
	dashVercelDetail      = "dash-vc-detail"
	dashVercelSettings    = "dash-vc-settings"

	dashFactoryUsage       = "dash-fx-usage"
	dashFactoryBoard       = "dash-fx-board"
	dashFactoryFeedback    = "dash-fx-feedback"
	dashFactoryLogs        = "dash-fx-logs"
	dashFactorySettings    = "dash-fx-settings"
	dashFactoryConnections = "dash-fx-connections"
	dashFactoryOverview    = "dash-fx-overview"

	dashAppBudget       = "dash-fb-budget"
	dashAppHome         = "dash-fb-home"
	dashAppTransactions = "dash-fb-transactions"
	dashAppReports      = "dash-fb-reports"
	dashAppSettings     = "dash-fb-settings"
	dashAppRecurring    = "dash-fb-recurring"
	dashAppGoals        = "dash-fb-goals"
	dashAppAccounts     = "dash-fb-accounts"
	dashAppAdd          = "dash-fb-add"
)

func siteForDashboard(spec rolecontext.MockUISpec, scr rolecontext.MockScreen, device string) string {
	layout := layoutOf(scr)
	if (&mockCtx{spec: spec}).plannerShell() {
		return dashPlanner(scr, layout, device == "mobile")
	}
	if proApp(spec) {
		switch spec.Mood {
		case "techy":
			return dashNeon(scr, layout)
		case "dark", "bold":
			return dashVercel(scr, layout)
		}
		return dashFactory(scr, layout)
	}
	return dashApp(scr, layout)
}

func dashPlanner(scr rolecontext.MockScreen, layout string, phone bool) string {
	pick := func(desktop, mobile string) string {
		if phone {
			return mobile
		}
		return desktop
	}
	w := screenWords(scr)
	switch layout {
	case layoutCalendar:
		if hasAny(w, "month", "monthly") && !phone {
			return dashPlannerMonth
		}
		return pick(dashPlannerWeek, dashPhoneDay)
	case layoutBoard:
		return pick(dashPlannerBoard, dashPhoneAnytime)
	case layoutSettings:
		return pick(dashPlannerViews, dashPhoneViews)
	case layoutForm:
		return pick(dashPlannerInbox, dashPhoneInbox)
	case layoutDetail:
		return pick(dashPlannerProject, dashPhoneToday)
	case layoutChart:
		return pick(dashAppReports, dashPhoneToday)
	}
	switch {
	case hasAny(w, "upcoming", "week", "weekly", "next"):
		return pick(dashPlannerUpcoming, dashPhoneUpcoming)
	case hasAny(w, "inbox"):
		return pick(dashPlannerInbox, dashPhoneInbox)
	case hasAny(w, "anytime", "someday", "backlog"):
		return pick(dashPlannerAnytime, dashPhoneAnytime)
	case hasAny(w, "project", "projects", "work"):
		return pick(dashPlannerProject, dashPhoneAnytime)
	}
	return pick(dashPlannerToday, dashPhoneToday)
}

func dashNeon(scr rolecontext.MockScreen, layout string) string {
	switch layout {
	case layoutChart:
		return dashNeonProjects
	case layoutDetail:
		return dashNeonProject
	case layoutSettings, layoutForm:
		return dashNeonSettings
	case layoutBoard:
		return dashFactoryBoard
	case layoutCalendar:
		return dashPlannerWeek
	}
	if hasAny(screenWords(scr), "project", "domain", "database") {
		return dashNeonProjects
	}
	return dashNeonBranches
}

func dashVercel(scr rolecontext.MockScreen, layout string) string {
	switch layout {
	case layoutChart:
		return dashVercelOverview
	case layoutDetail:
		return dashVercelDetail
	case layoutSettings, layoutForm:
		return dashVercelSettings
	case layoutBoard:
		return dashFactoryBoard
	case layoutCalendar:
		return dashPlannerWeek
	}
	if hasAny(screenWords(scr), "project", "overview", "home") {
		return dashVercelOverview
	}
	return dashVercelDeployments
}

func dashFactory(scr rolecontext.MockScreen, layout string) string {
	switch layout {
	case layoutChart:
		return dashFactoryUsage
	case layoutBoard:
		return dashFactoryBoard
	case layoutDetail:
		return dashFactoryOverview
	case layoutSettings:
		return dashFactoryConnections
	case layoutForm:
		return dashFactorySettings
	case layoutCalendar:
		return dashPlannerWeek
	}
	if hasAny(screenWords(scr), "feedback", "report", "inbox", "review") {
		return dashFactoryFeedback
	}
	return dashFactoryLogs
}

func dashApp(scr rolecontext.MockScreen, layout string) string {
	switch layout {
	case layoutChart:
		return dashAppHome
	case layoutBoard:
		return dashFactoryBoard
	case layoutDetail:
		return dashAppAccounts
	case layoutSettings:
		return dashAppSettings
	case layoutForm:
		return dashAppAdd
	case layoutCalendar:
		return dashAppRecurring
	}
	if dataScreen(scr) {
		return dashAppBudget
	}
	if hasAny(screenWords(scr), "goal", "target", "progress") {
		return dashAppGoals
	}
	return dashAppTransactions
}
