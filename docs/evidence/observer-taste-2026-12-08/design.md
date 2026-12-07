# Observer that learns the person: design and reasons

Every choice below is also a row in `decisions.tsv` with its evidence.

## The problem
The Observer decides for a person who is away. Today it knows a form the person filled in, plus two kinds of suggestion they must confirm by hand. That is stale self-report. The factory and the context creator must not hold taste, so taste has to be learned by the Observer from what the person does.

## What it learns, and how
- **Traits, not prose.** Eight axes: risk, pace, basis (gut or evidence), delegation, detail, design, voice, words. Each reading is a weighted mean of small signals pulled towards the middle, plus a confidence that grows with evidence (`internal/access/taste.go`). A reading below 0.2 confidence is not shown to the Observer; the prompt says a reading under 0.5 is a hint and never outweighs the spec.
- **Signals have a source** and a key, so re-measuring replaces and never piles up: `habit` (read from the record, no questions), `game` (a warm-up), `verdict` (a tap on a decision), `self` (the person says so, worth ten game signals).
- **Habits first, no effort:** share of recommended answers taken (delegation), commands allowed or denied by the person (risk), length and tone of their own messages (words, voice). Read again right before each Observer decision.
- **Games, not forms.** Four 30 to 40 second games, one tap per beat. The server owns what each choice means, so a page cannot send a made-up score. Each ends with "What I noticed", so the person gets something back and does not feel examined.
- **The person is in charge of the read.** The portrait states each trait as a sentence, lists the evidence, and lets the person say "I am more X" or forget the axis.
- **Decisions stay auditable.** Each log entry keeps question, options, choice, reason and `leaned_on`. A verdict is stored apart, keyed by the log line, and never rewrites the decision.
- **Targeting.** The in-context Watch this conversation or project button already existed; it is now the main action of the panel.

## Rejected
- A longer onboarding questionnaire: the person said they hate forms, and self-report is the weak signal.
- Letting the model infer the profile from raw history at decision time: costs tokens on every decision, cannot be shown to or corrected by the person.
- Scoring games in the browser: lets a page, or a bug, write evidence about a person.

## Safety limits added after review
- Traits never loosen the rules for a command. A check in code (`observer.Check`) refuses an `allow` of a command that deletes, resets, force-pushes or overwrites data, because the model ignored the same rule in the prompt in 6 of 9 repeat runs.
- Only the person a decision was made for may judge it; whoever switched the Observer on may not.
- What the Observer wrote for the person is not read back as how the person writes.
- "I am more X" and "In between" outweigh play and habits and survive a re-read; "Right call" counts less (0.4) than "Not me" (1.5).
