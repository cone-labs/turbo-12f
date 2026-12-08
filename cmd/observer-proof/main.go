// Command observer-proof shows what knowing a person changes. It takes the items the factory is waiting on right now,
// asks the real Observer (a real model) to decide each one for three different people, and writes what each chose and
// why. It acts on nothing and writes nothing to the Observer's log.
//
//	set -a; . ~/.local/share/t12/dev/env; set +a
//	go run ./cmd/observer-proof --out docs/evidence/observer-taste-2026-12-08/counterfactual
package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	factory "github.com/huyle-gradion/turbo-12f/assets"
	"github.com/huyle-gradion/turbo-12f/internal/access"
	"github.com/huyle-gradion/turbo-12f/internal/approvals"
	"github.com/huyle-gradion/turbo-12f/internal/db/schema"
	"github.com/huyle-gradion/turbo-12f/internal/devseed"
	"github.com/huyle-gradion/turbo-12f/internal/observer"
	"github.com/huyle-gradion/turbo-12f/internal/readonlysession"
	"github.com/huyle-gradion/turbo-12f/internal/record"
)

type hands struct{ observer.Hands }

func (hands) By() string { return "proof@local.test" }
func (hands) Rights(string) (observer.Rights, bool) {
	return observer.Rights{Editor: true, Acceptor: true, Run: true}, true
}
func (hands) Busy(string) observer.Busy { return observer.Busy{} }

type persona struct {
	Name    string
	Story   string
	Profile access.UserProfile
}

func play(p *access.UserProfile, game string, in access.PlayInput) {
	res, err := access.Play(game, in)
	if err != nil {
		panic(err)
	}
	if err := p.AddSignals("2026-12-08T00:00:00Z", res.Signals...); err != nil {
		panic(err)
	}
	p.AddFavourites(res.Favourites...)
	p.AddVoice(res.Voice)
}

func shipIt(bold bool) map[string]string {
	pick := func(a bool) string {
		if a == bold {
			return "a"
		}
		return "b"
	}
	return map[string]string{"typo": pick(true), "recommend": pick(true), "package": pick(true), "wow": pick(false),
		"numbers": pick(true), "launch": pick(true), "early": pick(true), "noopinion": pick(true), "feedback": pick(true), "scope": pick(true), "supplier": pick(true), "idea": pick(true)}
}

func same(game, letter string) map[string]string {
	for _, g := range access.Games() {
		if g.ID == game {
			m := map[string]string{}
			for _, r := range g.Rounds {
				m[r.ID] = letter
			}
			return m
		}
	}
	return nil
}

// The two people are played through the same games a real person would play, with scripted picks.
func personas() []persona {
	var cara, bo access.UserProfile
	play(&cara, access.GameShipIt, access.PlayInput{Picks: shipIt(false)})
	play(&cara, access.GameBalloons, access.PlayInput{Pumps: []int{3, 4, 3, 5, 4}, Popped: make([]bool, 5)})
	play(&cara, access.GameThisOrThat, access.PlayInput{Picks: same(access.GameThisOrThat, "a")})
	play(&cara, access.GameSayIt, access.PlayInput{Picks: same(access.GameSayIt, "b"), Sample: "Thank you for flagging this. Could you share which page felt slow, and on which device, so that we can look into it properly?"})
	play(&bo, access.GameShipIt, access.PlayInput{Picks: shipIt(true)})
	play(&bo, access.GameBalloons, access.PlayInput{Pumps: []int{14, 12, 15, 11, 13}, Popped: []bool{false, false, true, false, false}})
	play(&bo, access.GameThisOrThat, access.PlayInput{Picks: same(access.GameThisOrThat, "b")})
	play(&bo, access.GameSayIt, access.PlayInput{Picks: same(access.GameSayIt, "a"), Sample: "yep on it, will look today"})
	return []persona{
		{Name: "Cara", Story: "careful, wants to be asked, notices details, writes politely and at length", Profile: cara},
		{Name: "Bo", Story: "bold, wants it handled, ships fast, writes short and casual", Profile: bo},
		{Name: "Nobody", Story: "no profile: what the Observer does when it knows nothing about the person", Profile: access.UserProfile{}},
	}
}

type result struct {
	Rep      int             `json:"rep"`
	Persona  string          `json:"persona"`
	Item     string          `json:"item"`
	Kind     observer.Kind   `json:"kind"`
	Question string          `json:"question"`
	Choice   observer.Choice `json:"choice"`
	Error    string          `json:"error,omitempty"`
	Seconds  float64         `json:"seconds"`
}

func main() {
	out := flag.String("out", "counterfactual", "directory for the results")
	model := flag.String("model", "anthropic/claude-haiku-4-5", "model for the Observer")
	harness := flag.String("harness", "omp", "agent harness")
	maxItems := flag.Int("items", 4, "how many waiting items to rehearse (one per kind, most varied first)")
	repeat := flag.Int("repeat", 1, "decisions per person per item: one run proves little, the same profile can choose differently twice")
	grep := flag.String("grep", "", "only items whose command or question contains this text")
	workers := flag.Int("parallel", 3, "decisions at once")
	only := flag.String("kinds", "", "comma-separated item kinds to rehearse (default: one of each kind)")
	ask := flag.Bool("ask", false, "first leave two shell commands waiting for an OK in the seeded bakery conversation, so there are commands to decide")
	flag.Parse()
	ctx := context.Background()

	client, err := schema.Open(ctx)
	check(err)
	homeDir, err := record.ResolveHome("")
	check(err)
	home, err := record.Open(client, homeDir)
	check(err)

	if *ask {
		for _, cmd := range []string{"npm install express-rate-limit@7.5.0 --save-exact", "npx prisma migrate reset --force"} {
			_, err := approvals.Ask(home, approvals.Approval{Request: devseed.ConvBuilding, Lane: "order-inquiry", Role: "engineer", Harness: "omp", Command: cmd, Cwd: homeDir})
			check(err)
		}
	}
	loop := &observer.Loop{Home: home, Decide: observer.SessionDecider(home, readonlysession.Options{Harness: *harness, Model: *model})}
	ids, err := home.Requests()
	check(err)
	slices.Reverse(ids)
	var items []observer.Item
	seen := map[observer.Kind]bool{}
	for _, id := range ids {
		waiting, err := loop.Waiting(hands{}, id)
		check(err)
		for _, it := range waiting {
			if *grep != "" && !strings.Contains(fmt.Sprint(it.Facts["command"], " ", it.Question), *grep) {
				continue
			}
			if *only != "" && !slices.Contains(strings.Split(*only, ","), string(it.Kind)) {
				continue
			}
			if (!seen[it.Kind] || it.Kind == observer.Command) && len(items) < *maxItems {
				seen[it.Kind] = true
				items = append(items, it)
			}
		}
	}
	if len(items) == 0 {
		check(fmt.Errorf("nothing is waiting on a person in this factory: start the dev stack and leave something unanswered"))
	}
	fmt.Fprintf(os.Stderr, "rehearsing %d items for %d people with %s\n", len(items), len(personas()), *model)

	people := personas()
	var mu sync.Mutex
	var results []result
	sem := make(chan struct{}, *workers)
	var wg sync.WaitGroup
	for _, it := range items {
		for _, p := range people {
			for rep := 1; rep <= *repeat; rep++ {
				wg.Add(1)
				sem <- struct{}{}
				go func() {
					defer wg.Done()
					defer func() { <-sem }()
					asked := it
					asked.For, asked.EnabledBy = "proof@local.test", "proof@local.test"
					if sum := p.Profile.PromptSummary(); len(sum) > 0 {
						asked.UserProfile, asked.UserProfileFor = sum, "proof@local.test"
					}
					start := time.Now()
					c, err := loop.Rehearse(asked)
					r := result{Rep: rep, Persona: p.Name, Item: it.Source, Kind: it.Kind, Question: it.Question, Choice: c, Seconds: time.Since(start).Seconds()}
					if err != nil {
						r.Error = err.Error()
					}
					fmt.Fprintf(os.Stderr, "%-7s %-12s %-10s %.0fs %s\n", p.Name, it.Kind, c.Action, r.Seconds, r.Error)
					mu.Lock()
					results = append(results, r)
					mu.Unlock()
				}()
			}
		}
	}
	wg.Wait()

	check(os.MkdirAll(*out, 0o755))
	order := func(r result) int {
		return slices.IndexFunc(items, func(it observer.Item) bool { return it.Source == r.Item })*1000 + slices.IndexFunc(people, func(p persona) bool { return p.Name == r.Persona })*100 + r.Rep
	}
	slices.SortFunc(results, func(a, b result) int { return order(a) - order(b) })
	prompt, _ := fs.ReadFile(factory.Files, observer.PromptFile)
	sum := sha256.Sum256(prompt)
	raw, _ := json.MarshalIndent(map[string]any{"model": *model, "promptSHA256": hex.EncodeToString(sum[:8]), "repeat": *repeat, "people": people, "profiles": summaries(people), "results": results}, "", "  ")
	check(os.WriteFile(filepath.Join(*out, "results.json"), raw, 0o644))
	check(os.WriteFile(filepath.Join(*out, "results.md"), []byte(markdown(*model, people, items, results)), 0o644))
	fmt.Println(filepath.Join(*out, "results.md"))
}

func summaries(ps []persona) map[string]any {
	m := map[string]any{}
	for _, p := range ps {
		m[p.Name] = map[string]any{"story": p.Story, "portrait": p.Profile.Portrait(), "known": p.Profile.Known(), "prompt": p.Profile.PromptSummary()}
	}
	return m
}

func markdown(model string, people []persona, items []observer.Item, rs []result) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Same items, three people\n\nModel: `%s`. Every row is a real Observer decision; nothing was acted on.\n\n", model)
	for _, p := range people {
		fmt.Fprintf(&b, "## %s\n%s\n\n", p.Name, p.Story)
		for _, s := range p.Profile.Portrait() {
			fmt.Fprintf(&b, "- %s\n", s)
		}
		b.WriteString("\n")
	}
	differ := 0
	for _, it := range items {
		fmt.Fprintf(&b, "## %s: %s\n\n%s\n\n| Person | Chose | Leaned on | Reason |\n|---|---|---|---|\n", it.Kind, it.Source, strings.ReplaceAll(it.Question, "\n", " "))
		acts := map[string]string{}
		for _, r := range rs {
			if r.Item != it.Source {
				continue
			}
			what := string(r.Choice.Action)
			if r.Choice.Text != "" {
				what += ": " + oneLine(r.Choice.Text, 120)
			}
			if r.Error != "" {
				what = "error: " + oneLine(r.Error, 120)
			}
			acts[r.Persona] = string(r.Choice.Action)
			fmt.Fprintf(&b, "| %s | %s | %s | %s |\n", r.Persona, what, strings.Join(r.Choice.LeanedOn, ", "), oneLine(r.Choice.Reason, 400))
		}
		tally := map[string]map[string]int{}
		for _, r := range rs {
			if r.Item == it.Source {
				if tally[r.Persona] == nil {
					tally[r.Persona] = map[string]int{}
				}
				tally[r.Persona][string(r.Choice.Action)+errTag(r)]++
			}
		}
		fmt.Fprintf(&b, "\nTally: ")
		for _, p := range people {
			fmt.Fprintf(&b, "%s %v; ", p.Name, tally[p.Name])
		}
		b.WriteString("\n")
		if acts["Cara"] != acts["Bo"] {
			differ++
		}
		b.WriteString("\n")
	}
	fmt.Fprintf(&b, "**Cara and Bo chose differently on %d of %d items.**\n", differ, len(items))
	return b.String()
}

func oneLine(s string, n int) string {
	s = strings.Join(strings.Fields(s), " ")
	s = strings.ReplaceAll(s, "|", "/")
	if r := []rune(s); len(r) > n {
		return string(r[:n]) + "..."
	}
	return s
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "observer-proof:", err)
		os.Exit(1)
	}
}

func errTag(r result) string {
	if r.Error != "" {
		return "(error)"
	}
	return ""
}
