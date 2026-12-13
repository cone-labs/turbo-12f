package ui

import rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"

// The dashboard family is drawn from real app shells, in five looks, as the drawn flavours distinguished them:
//
//	planner  OpenTodo (a task app: today, upcoming, a week, a board, views); a phone gets OpenTodo's own phone pages
//	neon     Neon's console (techy mood): a global top bar, a project rail, a content panel with an info rail
//	vercel   Vercel's dashboard (dark and bold moods): a team switcher over an icon nav, bordered cards
//	factory  this factory's own UI (the other pro apps: a budget, a back office): a rail, dashed rules, cards
//	app      FlyBudget (every other app: a bakery's orders, a studio's hours): a dark rail beside light tables
//
// Which look an app has is decided once for the whole app, the same way the drawn flavours decide (plannerShell, proApp), so the
// shell does not change under the reader as they move between screens. A layout the look has no page for borrows the nearest
// page of another look (a board, a calendar).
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

// siteForDashboard names the site template a dashboard screen is drawn from on a device.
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

// dashPlanner is OpenTodo: a list is the page it is named after (upcoming, inbox, anytime) and today otherwise.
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

// dashNeon is Neon's console: a strip of usage figures over a table of projects, a table of branches, one project with its
// info rail and a settings form.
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

// dashVercel is Vercel's dashboard: project cards with a usage panel, a table of deployments, one deployment in full and a
// settings page of cards.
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

// dashFactory is this factory's own UI: usage graphs, a board, a log, an account form, a settings list and one run in full.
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

// dashApp is FlyBudget: a budget of used and limit rows, a table of what happened, a dashboard of charts, a settings page.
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
