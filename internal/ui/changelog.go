package ui

import "net/http"

const CurrentVersion = "0.3.20"

type changelogRelease struct {
	Version string   `json:"version"`
	Date    string   `json:"date"`
	Title   string   `json:"title"`
	Summary string   `json:"summary,omitempty"`
	Changes []string `json:"changes"`
}

type changelogPage struct {
	Version  string             `json:"version"`
	Build    string             `json:"build,omitempty"`
	Releases []changelogRelease `json:"releases"`
}

var factoryReleases = []changelogRelease{
	{
		Version: "0.3.20",
		Date:    "2026-12-18",
		Title:   "A false release finding no longer traps a fix lane",
		Summary: "When a release check stops showing a finding, the fix lane raised for it closes on its own and the release runs again, and every release check is now tried on apps that are known to be fine.",
		Changes: []string{
			"Closed a release fix lane when the new release checks no longer show its finding, instead of waiting for a code change that has nothing to change.",
			"Told a fix lane that the release re-checks on every build, so it stops asking a person to waive or close it.",
			"Ran every release probe on apps that are known to be fine, so a check that fails a good app is caught before it ships.",
		},
	},
	{
		Version: "0.3.19",
		Date:    "2026-12-18",
		Title:   "A 404 page no longer fails the release review",
		Summary: "The release review now checks a screen named like an error page by asking for an address that does not exist, instead of failing it for having no button that leads there.",
		Changes: []string{
			"Answered a Not Found, 404 or Forbidden screen by opening an address that does not exist, and failed it only when the app shows its home page there.",
			"Stopped reporting a screen named Error, 500 or Offline as unreachable, since no click or address can trigger it.",
		},
	},
	{
		Version: "0.3.18",
		Date:    "2026-12-18",
		Title:   "Every screen has a brief, and a release waits for every part",
		Summary: "Screens are briefed before they are built, the release review presses every control, a new project can no longer overwrite an old one, and the release waits until every part is merged.",
		Changes: []string{
			"Wrote a brief for every screen, with the outcome it serves, its one main action, its states and its real controls, and sent a draft back when a button leads somewhere its label does not say.",
			"Made the release review press every control and idle a started round, so dead or mislabelled controls and an opponent that scores alone block the release.",
			"Refused to confirm a new conversation into a project that already has that name, and suggested a free name instead.",
			"Held the release until every part is merged, so a stuck part no longer ends with a release pull request that is missing it.",
		},
	},
	{
		Version: "0.3.17",
		Date:    "2026-12-17",
		Title:   "The big choices are made by a person, with the options laid out",
		Summary: "Pages, core journey and look now come with real options and their trade-offs, a bare yes no longer settles them, and every plan states measurable outcomes that each requirement serves.",
		Changes: []string{
			"Offered at least two different options, with a trade-off each, for pages, core journey and look, and added Help me choose for daily users.",
			"Recorded whether each must-have was chosen, said or defaulted, and listed the defaulted ones in the plan as nobody weighed these.",
			"Required each plan to state outcomes with a measure and to say which outcome every requirement serves.",
			"Added t12 scoreboard, which scores a change on how much of it a person weighed and how well it traces.",
		},
	},
	{
		Version: "0.3.16",
		Date:    "2026-12-17",
		Title:   "A long run no longer loses its built parts",
		Summary: "A run keeps its GitHub sign-in for the whole job and puts each merged part on GitHub as it goes, so a late failure can no longer leave an empty repository behind a finished build.",
		Changes: []string{
			"Renewed a run's GitHub sign-in at the start unless it lasts the longest job, so the final push is not refused.",
			"Pushed merged parts to GitHub while the run goes on, and built again any part the record calls merged that GitHub does not hold.",
			"Showed the Try it online link as soon as the site is ready, without reloading the page.",
		},
	},
	{
		Version: "0.3.15",
		Date:    "2026-12-16",
		Title:   "A full-bleed first screen must fill the page",
		Summary: "When the brief says the first screen is full-bleed, the release review now measures it and fails a screen built as a framed card on a plain page.",
		Changes: []string{
			"Measured the first screen at 1280 px wide and failed the release review when it sits in a framed box with plain page around it.",
			"Asked the release reviewer to hold every other full-bleed screen in the brief to the same rule.",
		},
	},
	{
		Version: "0.3.14",
		Date:    "2026-12-16",
		Title:   "The designer's look wins over the first draft",
		Summary: "When the designer rewrites a line of the visual brief, builders now see only the designer's line, so a game's title screen is built as the scene it describes rather than a card.",
		Changes: []string{
			"Replaced each line of the first visual brief that the designer rewrites, so builders and the release review read one line per screen.",
		},
	},
	{
		Version: "0.3.13",
		Date:    "2026-12-16",
		Title:   "Release checks read less of the database",
		Summary: "A conversation's record stays checked when a build only adds new files, so the release page stops rereading every record and spends far less of the monthly database transfer.",
		Changes: []string{
			"Kept a checked record trusted when only new files, like screenshots, were added since, so only the newer part is checked again.",
		},
	},
	{
		Version: "0.3.12",
		Date:    "2026-12-16",
		Title:   "Games with moving pieces pass the screen check",
		Summary: "The screen check now covers the area a game's pieces move in, so a running game no longer fails as an unpredicted change, and database reads are counted per document kind.",
		Changes: []string{
			"Masked the area a game's moving pieces stay in, not each piece, so two runs of the same game screen match.",
			"Counted database reads per document kind, so the usage meter names the documents that cost the most transfer.",
		},
	},
	{
		Version: "0.3.11",
		Date:    "2026-12-16",
		Title:   "Live timers pass the screen check, and database transfer is split by statement",
		Summary: "A countdown or game loop no longer reads as an unpredicted screen change, and the usage meter now says which database statements spend the monthly transfer.",
		Changes: []string{
			"Masked the parts of a screen that move with the clock, like a countdown or a game loop, so they no longer fail the screen check.",
			"Split the database transfer meter by statement and added t12 db statements to list the ones that read the most.",
		},
	},
	{
		Version: "0.3.10",
		Date:    "2026-12-15",
		Title:   "The visual review finishes before it judges",
		Summary: "The release review that checks each screen against its visual brief now has the budget to finish, so a UI release gets a verdict instead of a blocked check.",
		Changes: []string{
			"Gave the release visual review a $1.00 budget for the whole review; at $0.25 it stopped before answering and held every UI release.",
		},
	},
	{
		Version: "0.3.9",
		Date:    "2026-12-15",
		Title:   "Every screen is built to a visual brief and checked against it",
		Summary: "A plan now carries a concrete look for every screen, games and festive sites get hand-drawn art instead of a plain card, the release review blocks screens that miss the brief, and Ask why answers on a cloud worker.",
		Changes: []string{
			"Required a visual brief before building any screen: direction, colours, type, layout, art and a line per screen.",
			"Gave games, events and festive sites a scene, characters and a display title in their brief, never a centred card on a plain page.",
			"Checked every named screen against the brief before release; a screen proven to miss it holds the release.",
			"Fixed Ask why on a cloud worker, which failed with \"Something went wrong\" after a minute.",
			"Let a part with a long prompt run its commands again; the guard had refused them.",
		},
	},
	{
		Version: "0.3.8",
		Date:    "2026-12-14",
		Title:   "Mocks are real website pages, with a designer and a plan reviewer",
		Summary: "Mocks are drawn from real website pages in your colours and words, a designer and a copywriter shape them, a reviewer lists the gaps in each plan, and a crash or a lost lease no longer takes a whole run or the server with it.",
		Changes: []string{
			"Built mocks from real website pages (landing, app, shop, countdown, blog, portfolio) in the project's colours, with a copywriter for their words and a designer who tunes mood, font and layout.",
			"Listed the gaps a builder would guess at in each plan ready to confirm; answer them or confirm as it is. T12_SPEC_JUDGE sets it to warn, block or off.",
			"Added motion to the progress marker, the theme switch, comment pins and the lists that open and close, and removed the pulsing rings.",
			"Moved the conversation header to the page header pattern, with the project above the title and Pause and Stop beside it.",
			"Drew a phone only for Mobile, kept a finished conversation done after its test site is published, and said to approve the Mock UI first when the plan is not open yet.",
			"Offered only Send back for a part stopped by a crash, parked a lane that panics while the others keep running, and reported a lost lease to the caller.",
			"Stopped writing sign-in links to the cloud log and sending the Gemini key in a URL, made a scan or record that cannot run fail closed, and kept a panic in a UI loop from stopping the server.",
		},
	},
	{
		Version: "0.3.7",
		Date:    "2026-12-08",
		Title:   "One connect dialog and side panels in the chat",
		Summary: "Fixes from running a real project on production: Gemini, Claude and GPT connect in one dialog, the chat hands its cards to side panels, and sign-off and the test site wait until every part is built.",
		Changes: []string{
			"Connected Gemini, Claude and GPT in one dialog with an API key or a sign-in file, and linked the security note to the factory docs.",
			"Moved the project name, the mock, the plan and the factory's decisions into side panels beside the chat that open when something new arrives, and made the chat as wide as a finished conversation.",
			"Held Sign off, Hold back, Release and the sign-off notification, the test site and Try it online until every part is built, cleared the notification once you sign off, and limited a project to one test site every 10 hours.",
			"Showed the Observer as off to anyone it is not watching for, instead of naming who switched it on.",
			"Gave menu rows equal padding, marked draft projects with a dashed edge, and showed Archive and Delete when you hover or focus a project.",
		},
	},
	{
		Version: "0.3.6",
		Date:    "2026-12-08",
		Title:   "Sign-up setup is the Observer warm-ups",
		Summary: "Sign-up setup now walks a new person through the six Observer warm-ups, one step each, on a screen that never scrolls, and the Account page keeps its fields in line while you check a handle.",
		Changes: []string{
			"Replaced the three sign-up questions with the six Observer warm-ups, one step each, so a new person teaches the Observer how they decide at once; any step can be skipped.",
			"Made sign-up setup fit one screen: the steps sit on the left, the current step uses the full width on the right with its options side by side, and Back and Skip stay in view.",
			"Stopped the Free line under a new handle on the Account page from pushing the Name and Email fields out of line.",
		},
	},
	{
		Version: "0.3.5",
		Date:    "2026-12-08",
		Title:   "The Observer learns how you decide",
		Summary: "The Observer now learns how you decide from six warm-up games, your habits and your taps, shows what it learned as a portrait you can correct, and never allows a destructive command. The conversation, project picker, Sign-off, Preferences and board were redesigned alongside.",
		Changes: []string{
			"Added six warm-ups (with Play all) that teach the Observer fourteen leanings, and a portrait with an evidence heatmap that shows what it learned and why. Each decision keeps its reason and carries Right call and Not me taps; the reason, the traits it leaned on and your tap stay private to you.",
			"Stopped the Observer from allowing a command that deletes, resets, force-pushes or overwrites data, however well it knows you, and made a profile save safe against another made at the same moment.",
			"Made the conversation read like a chat app, with a Worked for line under each reply that records the work behind it and streams live while it drafts, @ mentions of Choices, and Pause, Stop and Resume on the title of every tab.",
			"Turned the project picker into one search field that lists projects and repositories, takes a pasted GitHub link and creates a project from a typed name, and let you connect Gemini, Claude or GPT by pasting a key, with no terminal.",
			"Made Sign-off one page with a jump list, Preferences themed sections with Customised only and search, the board's progress track span the whole board, and every empty screen use one empty-state design.",
		},
	},
	{
		Version: "0.3.4",
		Date:    "2026-12-07",
		Title:   "Ask why works with your agy sign-in",
		Summary: "Ask why in the cloud now answers with the agent you connected, even when agy holds only a Google sign-in, and the factory explains how to fix a screen it could not capture.",
		Changes: []string{
			"Ask why runs on your own agy or omp connection through a cloud worker when you have no API key saved, so it no longer asks you to connect an AI you already connected. The first answer takes a minute or two.",
			"Told the spec writer how to fix a screen that no scenario step names, so a draft with a page such as How to Play is corrected instead of refused again and again.",
		},
	},
	{
		Version: "0.3.3",
		Date:    "2026-12-07",
		Title:   "Calmer motion, Pause animations, and a sharper interface",
		Summary: "Brings the factory in line with the turbo-12f design system: smoother, interruptible motion, a way to pause animations, a new search palette and notifications, and many accessibility fixes.",
		Changes: []string{
			"Moved every animation onto the design system's springs, so menus, panels and the diagram respond at once and settle without jumping, and layout changes no longer overshoot.",
			"Added Pause animations in your account menu and in Account settings to stop the racing stripes and other endless motion; your choice is remembered in this browser.",
			"Replaced the search palette with the design system's version: it reads well to screen readers, counts results as you type and matches whole words.",
			"Restyled notifications: each has an icon and a dismiss button, errors stay until you close them, and a repeated message bounces instead of stacking.",
			"Made tabs, theme and filter pickers single tab stops you move through with the arrow keys, with the selected option announced.",
			"Fixed page zoom when typing on iPhone, focus lost between question steps, the sidebar shortcut firing while typing, and disclosures that would not open.",
			"Made layouts mirror for right-to-left languages, stopped loading icons spinning when reduced motion is on, and raised small labels to a readable size.",
		},
	},
	{
		Version: "0.3.2",
		Date:    "2026-12-05",
		Title:   "Re-plan lanes, upfront questions, baseline preflight, and auto-resolve",
		Summary: "Adds Strategist lane re-planning, an in-app changelog and version badge, upfront clarifying questions, pre-build baseline preflight, and a toggle to auto-resolve technical questions.",
		Changes: []string{
			"Added a factory version badge, /changelog page, and non-blocking What's new sidebar indicator for each new release.",
			"Added Re-plan lanes on the Map tile (and t12 run --replan) to send unfinished lanes back to the Strategist while keeping already-merged lanes intact.",
			"Allowed answering blocked lanes while parallel sibling lanes are still running, kept approved and pre-deploy steps in Running state, and eliminated Overview main-thread stalls.",
			"Pushed product, edge-case, boundary, and existing-repo clarifying questions into the conversation phase before confirmation so runs execute with complete context.",
			"Added a pre-Strategist baseline preflight check (build, typecheck, lint on staging) that catches broken base commits upfront and recovers cleanly once fixed.",
			"Added an Auto-resolve technical questions switch in Team Settings (on by default) and Project Settings (inherit, on, or off) so the factory resolves non-trivial technical choices automatically while always pausing for unrecoverable errors.",
			"Prevented Analyzer and Engineer from pausing runs for minor mechanical errors like typecheck or lint failures, classifying remaining escalations as technical or unrecoverable.",
			"Fixed non-Operator Team Admin project deletion, stage-visibility filtering in activity and inbox feeds, replanned lane status and Kanban cleanup, and strict TypeScript mask types in e2e/t12/capture.ts.",
		},
	},
	{
		Version: "0.3.1",
		Date:    "2026-12-04",
		Title:   "Ask why, visibility rules, and team permissions",
		Summary: "Hotfix release resolving cloud Ask why, project visibility controls, image attachments for agy, and team-role permissions.",
		Changes: []string{
			"Added a cheap-model selector to Ask why and cloud fallback when signed in with agy Google OAuth.",
			"Fixed local Ask why runs failing with a transcript directory error.",
			"Opened Usage to all signed-in team members, scoped to projects and conversations they can see.",
			"Added per-project Visibility by state settings (Draft, Building, Review & Done) under Project Settings → Access.",
			"Unified conversation visibility across the sidebar, detail pages, and member activity feeds so drafts no longer 404.",
			"Added Delete controls for draft projects and Conversation Settings → General, respecting released-conversation rules.",
			"Switched factory project controls (Danger zone, archived project restore, safety preferences, rule suggestions, and quality view) to team-based roles instead of Operator.",
			"Enabled image attachments when running on the agy harness via read-only staged files.",
			"Stopped cloud workers from marking clean human-approval pauses (exit status 4) as failed runs.",
			"Split escalation questions into plain-language summaries with collapsible Technical details.",
		},
	},
	{
		Version: "0.3.0",
		Date:    "2026-12-03",
		Title:   "Team workspaces, roles, and cloud factory",
		Summary: "Team-scoped workspaces, role-based access, and Postgres-backed cloud execution.",
		Changes: []string{
			"Introduced team roles (Admin, PM, BA, Developer, Client) and per-team workspaces.",
			"Made GitHub, agy, and omp connections personal to each signed-in member.",
			"Moved factory state, runs, evidence, and conversations to Postgres for cloud and local parity.",
			"Added visual release checklists, parallel build lane overviews, and interactive Observer approvals.",
		},
	},
}

func (s *Server) changelogPage(w http.ResponseWriter, _ *http.Request, _ viewer) {
	writeJSON(w, http.StatusOK, changelogPage{
		Version:  CurrentVersion,
		Build:    s.appVersion(),
		Releases: factoryReleases,
	})
}
