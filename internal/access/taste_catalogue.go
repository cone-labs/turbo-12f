package access

// The catalogue of warm-ups. Every option says what it shows (a screen, a message, a choice) and what choosing it
// tells the Observer, in effects on axes. An option can touch several axes, and a round has three or four options, so
// one tap reads more than "this end or that end".

func fx(axis string, v float64) effect { return effect{axis, v} }

func o(id, title, hint, tag string, style map[string]string, fx ...effect) Option {
	return Option{ID: id, Title: title, Hint: hint, Style: style, effects: fx, tag: tag}
}

// st builds a style from key, value pairs.
func st(kv ...string) map[string]string {
	m := make(map[string]string, len(kv)/2)
	for i := 0; i+1 < len(kv); i += 2 {
		m[kv[i]] = kv[i+1]
	}
	return m
}

// screen is a small real screen of an imaginary bakery: the style says how it looks and what it says.
func screen(layout, bg, ink, accent, radius, density, font string, kv ...string) map[string]string {
	m := st("layout", layout, "bg", bg, "ink", ink, "accent", accent, "radius", radius, "density", density, "font", font)
	for i := 0; i+1 < len(kv); i += 2 {
		m[kv[i]] = kv[i+1]
	}
	return m
}

// mv is a small moving preview: the scene it happens in and how it moves.
func mv(scene, move string) map[string]string {
	return st("layout", "motion", "scene", scene, "move", move)
}

var games = []Game{
	{
		ID: GameThisOrThat, Kind: "duel", Title: "Pick your screen", Seconds: 60,
		Blurb: "Nine small screens from an imaginary bakery. Tap the one you would rather use.",
		Rounds: []Round{
			{ID: "calm", Prompt: "A page for the bakery", Options: []Option{
				o("a", "Quiet", "", "airy layouts", screen("page", "#F7F4EF", "#2B2B2B", "#2B2B2B", "4", "airy", "sans", "headline", "Bread, baked at dawn", "body", "Order by 6pm for tomorrow.", "cta", "Order"), fx("look", -0.8)),
				o("b", "Lively", "", "lively layouts", screen("page", "#FFF1D6", "#3A2A1A", "#C2410C", "16", "dense", "rounded", "headline", "Fresh out of the oven!", "body", "Sourdough, rolls, cinnamon buns. Pick yours.", "cta", "Grab a loaf", "tag", "NEW"), fx("look", 0.8)),
				o("c", "Editorial", "", "editorial pages", screen("page", "#F3EEE6", "#2A2118", "#7A3E1D", "2", "airy", "serif", "headline", "The Crumb & Co. Journal", "body", "Notes on flour, patience and the long rise.", "cta", "Read on"), fx("novelty", -0.4)),
				o("d", "Experimental", "", "experimental pages", screen("page", "#111111", "#F5F5F5", "#A3FF12", "0", "dense", "sans", "headline", "RISE", "body", "Bread, cut in two ways.", "cta", "Enter", "big", "1"), fx("novelty", 0.8), fx("look", 0.5)),
			}},
			{ID: "palette", Prompt: "Pick a mood", Options: []Option{
				o("a", "Warm", "", "warm palette", screen("page", "#FBEBD9", "#4A2E1B", "#A34F22", "12", "airy", "sans", "headline", "Good morning", "body", "The first loaves are out.", "cta", "See today")),
				o("b", "Cool", "", "cool palette", screen("page", "#E6EEF7", "#1B2F4A", "#2D5FC4", "12", "airy", "sans", "headline", "Good morning", "body", "The first loaves are out.", "cta", "See today")),
				o("c", "Earthy", "", "earthy palette", screen("page", "#E4E0D2", "#33382A", "#4F5C33", "8", "airy", "sans", "headline", "Good morning", "body", "The first loaves are out.", "cta", "See today")),
				o("d", "Loud", "", "bold palette", screen("page", "#2B1055", "#FFF4FF", "#FF4FA3", "12", "airy", "sans", "headline", "Good morning", "body", "The first loaves are out.", "cta", "See today"), fx("novelty", 0.6), fx("look", 0.5)),
			}},
			{ID: "type", Prompt: "Pick a typeface", Options: []Option{
				o("a", "Serif", "", "serif type", screen("page", "#FFFFFF", "#1B1B1B", "#1B1B1B", "6", "airy", "serif", "headline", "Crumb & Co.", "body", "Bread, the slow way.", "cta", "Visit"), fx("novelty", -0.4), fx("voice", 0.4)),
				o("b", "Clean sans", "", "sans type", screen("page", "#FFFFFF", "#1B1B1B", "#1B1B1B", "6", "airy", "sans", "headline", "Crumb & Co.", "body", "Bread, the slow way.", "cta", "Visit"), fx("look", -0.2)),
				o("c", "Mono", "", "mono type", screen("page", "#FFFFFF", "#1B1B1B", "#1B1B1B", "6", "airy", "mono", "headline", "Crumb & Co.", "body", "Bread, the slow way.", "cta", "Visit")),
				o("d", "Display: big and tight", "", "display type", screen("page", "#FFFFFF", "#1B1B1B", "#1B1B1B", "6", "airy", "sans", "headline", "Crumb & Co.", "body", "Bread, the slow way.", "cta", "Visit", "big", "1")),
			}},
			{ID: "dash", Prompt: "Your shop's numbers, today", Options: []Option{
				o("a", "A few big numbers", "", "", screen("stats", "#F7F4EF", "#2B2B2B", "#2B2B2B", "8", "airy", "sans"), fx("detail", -0.7), fx("look", -0.4)),
				o("b", "A chart first", "", "", screen("chart", "#F2F5FA", "#1B2F4A", "#2D5FC4", "8", "airy", "sans"), fx("basis", 0.6), fx("look", 0.3)),
				o("c", "Every row, sortable", "", "", screen("table", "#FFFFFF", "#1E1E1E", "#4A4E69", "4", "dense", "mono"), fx("detail", 0.8), fx("basis", 0.5), fx("structure", 0.3)),
				o("d", "One plain sentence", "", "", screen("sentence", "#FFF8EE", "#3A2A1A", "#A34F22", "12", "airy", "serif", "body", "You sold 142 loaves today, 12 more than yesterday."), fx("detail", -0.4), fx("voice", -0.2)),
			}},
			{ID: "hello", Prompt: "The order button says", Options: []Option{
				o("a", "Let's get baking!", "", "", screen("button", "#F1F1F1", "#1E1E1E", "#1E1E1E", "8", "airy", "sans", "cta", "Let's get baking!"), fx("voice", -0.7), fx("warmth", 0.5)),
				o("b", "Place your order", "", "", screen("button", "#F1F1F1", "#1E1E1E", "#1E1E1E", "8", "airy", "sans", "cta", "Place your order"), fx("voice", 0.6)),
				o("c", "Buy now", "", "", screen("button", "#F1F1F1", "#1E1E1E", "#1E1E1E", "8", "airy", "sans", "cta", "Buy now"), fx("directness", 0.7), fx("pace", 0.3)),
				o("d", "Get my bread", "", "", screen("button", "#F1F1F1", "#1E1E1E", "#1E1E1E", "8", "airy", "sans", "cta", "Get my bread"), fx("voice", -0.2), fx("warmth", 0.2)),
			}},
			{ID: "oops", Prompt: "When a payment fails, the screen says", Options: []Option{
				o("a", "Short and plain", "", "", screen("toast", "#F4F4F5", "#1E1E1E", "#1E1E1E", "8", "airy", "sans", "body", "Payment didn't go through. Try again.", "cta", "Try again"), fx("brevity", -0.4), fx("voice", 0.2)),
				o("b", "Light", "", "", screen("toast", "#FFF1D6", "#3A2A1A", "#C2410C", "16", "airy", "rounded", "body", "Oops, that didn't work \U0001F605", "cta", "Try again"), fx("warmth", 0.6), fx("voice", -0.7)),
				o("c", "Exact", "", "", screen("toast", "#FFFFFF", "#1E1E1E", "#4A4E69", "4", "dense", "mono", "body", "Your bank declined the card. Try another card.", "cta", "Retry"), fx("directness", 0.7), fx("detail", 0.5)),
				o("d", "Kind and full", "", "", screen("toast", "#F7F4EF", "#2B2B2B", "#7A3E1D", "12", "airy", "serif", "body", "We couldn't take your payment, and nothing was charged. Want to try another card?", "cta", "Try another card"), fx("warmth", 0.3), fx("voice", 0.4), fx("brevity", 0.6)),
			}},
			{ID: "nav", Prompt: "Finding your way around", Options: []Option{
				o("a", "Tabs on top", "", "top tabs", screen("nav", "#FFFFFF", "#1E1E1E", "#1E1E1E", "6", "airy", "sans", "nav", "top"), fx("structure", 0.3), fx("look", -0.3)),
				o("b", "A side menu", "", "side menu", screen("nav", "#FFFFFF", "#1E1E1E", "#1E1E1E", "6", "airy", "sans", "nav", "side"), fx("detail", 0.4), fx("structure", 0.4)),
				o("c", "A bar at the bottom", "", "bottom bar", screen("nav", "#FFFFFF", "#1E1E1E", "#1E1E1E", "6", "airy", "sans", "nav", "bottom"), fx("pace", 0.2), fx("look", 0.2)),
				o("d", "Just search", "", "search first", screen("nav", "#FFFFFF", "#1E1E1E", "#1E1E1E", "6", "airy", "sans", "nav", "search"), fx("pace", 0.5), fx("novelty", 0.5)),
			}},
			{ID: "hero", Prompt: "The first thing a visitor sees", Options: []Option{
				o("a", "A big picture", "", "photo-led pages", screen("hero", "#EAD7C3", "#2B1B0E", "#B5651D", "8", "dense", "sans", "hero", "photo", "headline", "Show them the cake"), fx("look", 0.4)),
				o("b", "Big words", "", "words-led pages", screen("hero", "#FFFFFF", "#111111", "#111111", "8", "airy", "sans", "hero", "words", "headline", "Cakes for people who are late to everything."), fx("look", -0.4)),
				o("c", "A short film", "", "video pages", screen("hero", "#1B1B1B", "#F5F5F5", "#FF4FA3", "12", "dense", "sans", "hero", "video", "headline", "Watch the dough rise"), fx("novelty", 0.5), fx("look", 0.4)),
				o("d", "A price and a button", "", "direct pages", screen("hero", "#F1F1F1", "#1E1E1E", "#D92D20", "6", "airy", "sans", "hero", "price", "headline", "Birthday cake, \u00A338"), fx("directness", 0.6), fx("pace", 0.4)),
			}},
			{ID: "light", Prompt: "Late at night, you want", Options: []Option{
				o("a", "Dark", "", "dark mode", screen("page", "#15161A", "#ECECEC", "#C084FC", "12", "airy", "sans", "headline", "Orders", "body", "Three left to pack.", "cta", "Open")),
				o("b", "Light", "", "light mode", screen("page", "#FFFFFF", "#16161A", "#7A5AF8", "12", "airy", "sans", "headline", "Orders", "body", "Three left to pack.", "cta", "Open")),
				o("c", "Whatever my phone says", "", "follows the system", screen("page", "#F1F1F1", "#16161A", "#4A4E69", "12", "airy", "sans", "headline", "Orders", "body", "Three left to pack.", "cta", "Open")),
				o("d", "Warm and dim", "", "warm dim mode", screen("page", "#2A1F18", "#F3E3D0", "#E39B5A", "12", "airy", "serif", "headline", "Orders", "body", "Three left to pack.", "cta", "Open")),
			}},
		},
	},
	{
		ID: GameShipIt, Kind: "scenario", Title: "Ship it?", Seconds: 90,
		Blurb: "Twelve small dilemmas from a working week. No right answer; I only want yours.",
		Rounds: []Round{
			{ID: "typo", Prompt: "Friday, 5pm. Checkout works. The thank-you email has a typo.", Options: []Option{
				o("a", "Ship it, fix it Monday", "", "", nil, fx("pace", 0.7), fx("risk", 0.3)),
				o("b", "Fix it first", "", "", nil, fx("pace", -0.6), fx("detail", 0.4)),
				o("c", "Ship it, and tell the team there is a typo", "", "", nil, fx("pace", 0.4), fx("warmth", 0.3)),
				o("d", "Ask someone else to fix it, then ship", "", "", nil, fx("autonomy", 0.4)),
			}},
			{ID: "recommend", Prompt: "The factory asks which payment provider to use. It recommends one.", Options: []Option{
				o("a", "Go with its recommendation", "", "", nil, fx("autonomy", 0.7)),
				o("b", "Show me the options", "", "", nil, fx("autonomy", -0.6), fx("detail", 0.3)),
				o("c", "Go with it, but tell me why", "", "", nil, fx("autonomy", 0.3), fx("detail", 0.3), fx("basis", 0.3)),
				o("d", "Ask me for a quick yes or no", "", "", nil, fx("autonomy", -0.3), fx("pace", 0.2)),
			}},
			{ID: "package", Prompt: "A tool wants to install a package nobody on the team has heard of.", Options: []Option{
				o("a", "Let it run", "", "", nil, fx("risk", 0.7)),
				o("b", "Hold until someone checks", "", "", nil, fx("risk", -0.7)),
				o("c", "Let it run, in a throwaway sandbox first", "", "", nil, fx("basis", 0.3)),
				o("d", "Look at it myself, now", "", "", nil, fx("risk", -0.3), fx("detail", 0.5), fx("autonomy", -0.4)),
			}},
			{ID: "wow", Prompt: "Two designs. One is safe. One is a wow.", Options: []Option{
				o("a", "The safe one", "", "", nil, fx("risk", -0.5), fx("look", -0.2)),
				o("b", "The wow", "", "", nil, fx("risk", 0.5), fx("look", 0.4), fx("novelty", 0.4)),
				o("c", "Show both to ten customers", "", "", nil, fx("basis", 0.6)),
				o("d", "The safe layout with one wow detail", "", "small wow details", nil),
			}},
			{ID: "numbers", Prompt: "The test says version B wins by a hair. You like A.", Options: []Option{
				o("a", "Follow the numbers", "", "", nil, fx("basis", 0.7)),
				o("b", "Trust my taste", "", "", nil, fx("basis", -0.7)),
				o("c", "Run a bigger test", "", "", nil, fx("basis", 0.4), fx("pace", -0.3)),
				o("d", "Ask a few customers what they think", "", "", nil, fx("basis", -0.3), fx("warmth", 0.2)),
			}},
			{ID: "launch", Prompt: "Launch day. The client wants one more change.", Options: []Option{
				o("a", "Squeeze it in", "", "", nil, fx("risk", 0.6), fx("pace", 0.4)),
				o("b", "It waits for the next release", "", "", nil, fx("risk", -0.5), fx("pace", -0.3)),
				o("c", "Squeeze it in if it is tiny, otherwise wait", "", "", nil, fx("basis", 0.2)),
				o("d", "Offer a workaround and a date", "", "", nil, fx("warmth", 0.3), fx("structure", 0.3), fx("directness", -0.2)),
			}},
			{ID: "early", Prompt: "A part finished early. Two small issues are left.", Options: []Option{
				o("a", "Approve it with notes", "", "", nil, fx("pace", 0.6), fx("detail", -0.4)),
				o("b", "Send it back", "", "", nil, fx("detail", 0.7), fx("pace", -0.4)),
				o("c", "Approve it, and book the two issues for later", "", "", nil, fx("pace", 0.4), fx("structure", 0.4)),
				o("d", "Ask the engineer how risky the two issues are", "", "", nil, fx("basis", 0.3), fx("autonomy", -0.2), fx("warmth", 0.2)),
			}},
			{ID: "noopinion", Prompt: "A question you have no strong opinion about.", Options: []Option{
				o("a", "Let the Observer pick", "", "", nil, fx("autonomy", 0.8)),
				o("b", "Ask me", "", "", nil, fx("autonomy", -0.5)),
				o("c", "Pick, then tell me tonight", "", "", nil, fx("autonomy", 0.5)),
				o("d", "Pick whatever is cheapest to undo", "", "", nil, fx("risk", -0.3), fx("autonomy", 0.3), fx("basis", 0.2)),
			}},
			{ID: "feedback", Prompt: "A customer complains about the shop in public.", Options: []Option{
				o("a", "Reply right away", "", "", nil, fx("pace", 0.5), fx("directness", 0.3), fx("warmth", 0.2)),
				o("b", "Take an hour and write it well", "", "", nil, fx("pace", -0.4), fx("detail", 0.4), fx("voice", 0.3)),
				o("c", "Message them privately first", "", "", nil, fx("warmth", 0.5), fx("directness", -0.3)),
				o("d", "Let whoever runs the shop answer", "", "", nil, fx("autonomy", -0.3), fx("structure", 0.3)),
			}},
			{ID: "scope", Prompt: "The client's request keeps growing.", Options: []Option{
				o("a", "Say yes, we will find a way", "", "", nil, fx("risk", 0.4), fx("warmth", 0.4), fx("structure", -0.4)),
				o("b", "Hold the line on what was agreed", "", "", nil, fx("structure", 0.6), fx("directness", 0.5)),
				o("c", "Sit down together and re-plan", "", "", nil, fx("structure", 0.4), fx("warmth", 0.3), fx("autonomy", -0.2)),
				o("d", "Say yes, and price the extras", "", "", nil, fx("structure", 0.4), fx("directness", 0.3)),
			}},
			{ID: "supplier", Prompt: "A supplier's quote looks fine on paper, but something feels off.", Options: []Option{
				o("a", "Walk away, the feeling is enough", "", "", nil, fx("basis", -0.7)),
				o("b", "Check their references first", "", "", nil, fx("basis", 0.5)),
				o("c", "Sign it, the paper is what counts", "", "", nil, fx("basis", 0.3), fx("risk", 0.3)),
				o("d", "Ask someone who has worked with them", "", "", nil, fx("basis", -0.3), fx("warmth", 0.3)),
			}},
			{ID: "idea", Prompt: "Halfway through the week, a better idea turns up.", Options: []Option{
				o("a", "Switch to it now", "", "", nil, fx("structure", -0.7), fx("novelty", 0.3)),
				o("b", "Note it for the next round", "", "", nil, fx("structure", 0.6)),
				o("c", "Try it in one small corner first", "", "", nil, fx("structure", -0.2), fx("risk", -0.2)),
				o("d", "Ask the team what they think", "", "", nil, fx("autonomy", -0.2), fx("warmth", 0.3)),
			}},
		},
	},
	{
		ID: GameBalloons, Kind: "balloons", Title: "Balloons", Seconds: 30,
		Blurb: "Pump to earn. Each pump is worth a coin, but any balloon can pop. Collect before it does.",
	},
	{
		ID: GameSayIt, Kind: "voice", Title: "Say it your way", Seconds: 60,
		Blurb: "Five everyday messages. Pick the reply you would actually send, then say one in your own words.",
		Rounds: []Round{
			{ID: "ready", Prompt: "\u201cIs the homepage ready?\u201d", Options: []Option{
				o("a", "Yep, ship it.", "", "", st("layout", "chat"), fx("voice", -0.5), fx("brevity", -0.8)),
				o("b", "It looks good to me. Two small things first, then it can go out.", "", "", st("layout", "chat"), fx("voice", 0.4), fx("brevity", 0.6)),
				o("c", "Looks great \U0001F389 let's go!", "", "", st("layout", "chat"), fx("warmth", 0.6), fx("voice", -0.6), fx("brevity", -0.4)),
				o("d", "Not yet. The footer link is broken and the mobile menu clips. Fix both, then ship.", "", "", st("layout", "chat"), fx("directness", 0.7), fx("detail", 0.5), fx("brevity", 0.2)),
			}},
			{ID: "failed", Prompt: "A part fails a check.", Options: []Option{
				o("a", "Nope, redo it.", "", "", st("layout", "chat"), fx("voice", -0.4), fx("brevity", -0.8), fx("directness", 0.5)),
				o("b", "Not yet: the check failed on the order form. Please fix that and try again.", "", "", st("layout", "chat"), fx("voice", 0.5), fx("brevity", 0.6)),
				o("c", "Close! One check failed on the order form. Can you take another look?", "", "", st("layout", "chat"), fx("warmth", 0.5), fx("directness", -0.2)),
				o("d", "Check failed: order form, line 44. Redo.", "", "", st("layout", "chat"), fx("directness", 0.6), fx("detail", 0.4), fx("brevity", -0.5)),
			}},
			{ID: "thanks", Prompt: "Thanking the team for good work.", Options: []Option{
				o("a", "Nice one! \U0001F64C", "", "", st("layout", "chat"), fx("voice", -0.8), fx("brevity", -0.6), fx("warmth", 0.5)),
				o("b", "Thank you. This is exactly what I hoped for.", "", "", st("layout", "chat"), fx("voice", 0.6)),
				o("c", "I really appreciate the care in this. It shows.", "", "", st("layout", "chat"), fx("warmth", 0.6), fx("voice", 0.2)),
				o("d", "Looks right. Merged.", "", "", st("layout", "chat"), fx("warmth", -0.4), fx("brevity", -0.6)),
			}},
			{ID: "disagree", Prompt: "You disagree with a suggestion.", Options: []Option{
				o("a", "Hmm, I'd rather not.", "", "", st("layout", "chat"), fx("voice", -0.5), fx("brevity", -0.6)),
				o("b", "I see the point, but I would prefer another way, because customers expect it.", "", "", st("layout", "chat"), fx("voice", 0.5), fx("brevity", 0.7)),
				o("c", "I hear you. I'd like to try it my way first, then we compare?", "", "", st("layout", "chat"), fx("warmth", 0.4), fx("structure", 0.2), fx("directness", -0.1)),
				o("d", "No. Customers expect it.", "", "", st("layout", "chat"), fx("directness", 0.8), fx("brevity", -0.6)),
			}},
			{ID: "deadline", Prompt: "You are going to miss the deadline.", Options: []Option{
				o("a", "Heads up: we will be a day late.", "", "", st("layout", "chat"), fx("directness", 0.3), fx("brevity", -0.4)),
				o("b", "Sorry, we need one more day. Here is what is left.", "", "", st("layout", "chat"), fx("warmth", 0.4), fx("voice", 0.3), fx("brevity", 0.4)),
				o("c", "We slipped. New date: Friday. Cause: the payment review took longer.", "", "", st("layout", "chat"), fx("directness", 0.5), fx("structure", 0.4), fx("detail", 0.3)),
				o("d", "Running a little behind \U0001F62C nearly there!", "", "", st("layout", "chat"), fx("warmth", 0.3), fx("voice", -0.5), fx("directness", -0.4)),
			}},
		},
	},
	{
		ID: GameFeelIt, Kind: "duel", Title: "Feel it", Seconds: 60,
		Blurb: "Five ways for the same thing to move. Tap the one that feels right, and press Replay to see it again.",
		Rounds: []Round{
			{ID: "menu", Prompt: "A menu opens", Options: []Option{
				o("a", "Grows from the button", "Eases out of where you pressed.", "growing menus", mv("menu", "grow"), fx("motion", 0.4), fx("tempo", 0.2)),
				o("b", "Fades in", "Just gets clearer.", "quiet menus", mv("menu", "fade"), fx("motion", -0.3), fx("tempo", -0.2)),
				o("c", "Slides in from the side", "Comes from the edge.", "sliding menus", mv("menu", "slide"), fx("motion", 0.3), fx("tempo", 0.5)),
				o("d", "Just appears", "No movement at all.", "instant menus", mv("menu", "none"), fx("motion", -0.8), fx("tempo", 0.6)),
			}},
			{ID: "row", Prompt: "A new row joins a list", Options: []Option{
				o("a", "Pushes in", "Drops into place.", "pushed-in rows", mv("row", "push"), fx("motion", 0.3), fx("tempo", 0.3)),
				o("b", "Springs in", "A little bounce on arrival.", "springy lists", mv("row", "spring"), fx("motion", 0.8), fx("tempo", -0.3)),
				o("c", "Fades in", "Appears where it belongs.", "fading rows", mv("row", "fade"), fx("motion", -0.3), fx("tempo", -0.1)),
				o("d", "Just appears", "No movement at all.", "instant lists", mv("row", "none"), fx("motion", -0.8), fx("tempo", 0.6)),
			}},
			{ID: "press", Prompt: "You press a button", Options: []Option{
				o("a", "A small squeeze", "It dips and comes back.", "press squeeze", mv("press", "squeeze"), fx("motion", 0.2), fx("tempo", 0.5)),
				o("b", "A glow", "It brightens.", "press glow", mv("press", "glow"), fx("motion", -0.2), fx("tempo", 0.3)),
				o("c", "A springy return", "It dips and bounces back.", "springy buttons", mv("press", "bounce"), fx("motion", 0.7), fx("tempo", -0.3)),
				o("d", "Nothing", "The label changes, that is all.", "plain buttons", mv("press", "none"), fx("motion", -0.8), fx("tempo", 0.5)),
			}},
			{ID: "done", Prompt: "Something finishes", Options: []Option{
				o("a", "A settle", "A little overshoot, then still.", "settling finishes", mv("done", "settle"), fx("motion", 0.4)),
				o("b", "A quiet tick", "It appears and stays.", "quiet finishes", mv("done", "fade"), fx("motion", -0.4), fx("tempo", 0.2)),
				o("c", "A pop", "It bursts in with some bounce.", "popping finishes", mv("done", "pop"), fx("motion", 0.9), fx("tempo", -0.2)),
				o("d", "Nothing", "It is just there.", "plain finishes", mv("done", "none"), fx("motion", -0.8), fx("tempo", 0.5)),
			}},
			{ID: "loading", Prompt: "While it loads", Options: []Option{
				o("a", "A calm bar", "A bar fills and nothing else.", "calm loading", screen("loading", "#F7F4EF", "#2B2B2B", "#2B2B2B", "4", "airy", "sans", "loading", "bar"), fx("motion", -0.2), fx("tempo", -0.3)),
				o("b", "A skeleton of the page", "The shape of what is coming.", "skeleton loading", screen("loading", "#FFFFFF", "#2B2B2B", "#2B2B2B", "8", "airy", "sans", "loading", "skeleton"), fx("motion", 0.1)),
				o("c", "Something playful", "Dots that hop.", "playful loading", screen("loading", "#FFF1D6", "#3A2A1A", "#C2410C", "20", "airy", "rounded", "loading", "playful"), fx("motion", 0.7), fx("novelty", 0.3)),
				o("d", "Nothing: it just appears", "The page is simply there.", "instant pages", screen("loading", "#FFFFFF", "#2B2B2B", "#2B2B2B", "8", "airy", "sans", "loading", "none"), fx("motion", -0.8), fx("tempo", 0.6)),
			}},
		},
	},
	{
		ID: GameMatters, Kind: "pick", Title: "What matters", Seconds: 20, Pick: 3,
		Blurb: "Sixteen things a project can be about. Pick the three you would protect first.",
		Rounds: []Round{
			{ID: "values", Prompt: "Pick three", Options: []Option{
				o("speed", "Speed", "Out the door this week.", "values speed", nil, fx("pace", 0.7), fx("risk", 0.2)),
				o("quality", "Quality", "Right, even if it is later.", "values quality", nil, fx("pace", -0.5), fx("detail", 0.5)),
				o("safety", "Safety", "Nothing hard to undo.", "values safety", nil, fx("risk", -0.7), fx("structure", 0.3)),
				o("delight", "Delight", "People smile when they use it.", "values delight", nil, fx("look", 0.5), fx("warmth", 0.4)),
				o("learning", "Learning", "Try the thing we have not tried.", "values learning", nil, fx("novelty", 0.6), fx("risk", 0.2)),
				o("simplicity", "Simplicity", "Less, done clearly.", "values simplicity", nil, fx("look", -0.5), fx("detail", -0.4)),
				o("control", "Control", "I see and approve the moves.", "values control", nil, fx("autonomy", -0.6), fx("detail", 0.3)),
				o("proof", "Proof", "Numbers over opinions.", "values proof", nil, fx("basis", 0.7)),
				o("craft", "Craft", "The small details are right.", "values craft", nil, fx("detail", 0.6), fx("look", 0.2)),
				o("people", "People", "The team and the customer first.", "values people", nil, fx("warmth", 0.7), fx("directness", -0.2)),
				o("order", "Order", "A plan, and we stick to it.", "values order", nil, fx("structure", 0.7)),
				o("candour", "Candour", "Say the hard thing plainly.", "values candour", nil, fx("directness", 0.7)),
				o("instinct", "Instinct", "Go with what feels right.", "values instinct", nil, fx("basis", -0.7)),
				o("trust", "Trust", "Let the team run with it.", "values trust", nil, fx("autonomy", 0.6)),
				o("flex", "Room to change", "Plans bend when they should.", "values flexibility", nil, fx("structure", -0.6)),
				o("proven", "Proven", "What already works, done well.", "values the proven", nil, fx("novelty", -0.6)),
			}},
		},
	},
}
