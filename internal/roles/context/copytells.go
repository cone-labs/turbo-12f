package rolecontext

import "regexp"

// Rules derived from Taste Skill's copy-tells reference (Leon Lin, MIT licence, github.com/Leonxlnx/taste-skill, version 2.5.1).

type copyTell struct {
	re     *regexp.Regexp
	reason string
}

func tell(reason, pattern string) copyTell {
	return copyTell{regexp.MustCompile(`(?i)` + pattern), reason}
}

var copyTells = []copyTell{
	tell("a model's pet word that stands in for a fact", `\b(delve|tapestry|testament to|embark|beacon|multifaceted|paradigm|myriad|plethora|meticulous(ly)?|intricate|interplay|garner|unlock(s|ing)?|unleash(es|ing)?|empower(s|ing)?|supercharge|turbocharge|seamless(ly)?|effortless(ly)?|cutting-edge|revolutionary|transformative|holistic|next-level|next-generation|world-class|best-in-class|game-chang(er|ing)|state-of-the-art|synergy|leverage|reimagine[sd]?|robust|powerful|unparalleled|unrivall?ed)\b`),
	tell("a stock line", `in today'?s (fast-paced|digital|modern)|the future of \w+ is here|say goodbye to|whether you'?re|join thousands|trusted by (teams|thousands)|imagine a world|ready to (transform|take|elevate)|look no further|one-stop shop|made simple\b|at your fingertips|in just a few clicks|it'?s not just a|not only .+ but also|here'?s the thing|let that sink in`),
	tell("a virtue word a page says about itself; show it with a fact", `\b(honest(ly)?|genuine(ly)?|truly|actually|simply|thoughtful(ly)?|carefully|intentional(ly)?|dependable)\b`),
	tell("an em dash or exclamation mark", `—|!`),
	tell("a 'not X but Y' frame; state the positive fact alone", `\bnot (just|only|merely) |\b(isn'?t|aren'?t|wasn'?t|doesn'?t|don'?t) [^.,;]{1,40}[,;] (it'?s|they'?re|we'?re|but)\b|\brather than\b`),
	tell("a run of 'no X, no Y'", `^no [\w-]+( [\w-]+)?[,.] no\b`),
	tell("the page talking about itself", `\b(this section|below,? you'?ll find|here are \d|we'?ve added|scroll down)\b`),
	tell("the default cast of model pages; use a name that fits this project's town and trade", `\b(priya|okafor|amara|aisha|marcus|dana|nora|elara|lena m\b|tomas|theo|fieldnote|kestrel|halcyon|brightloop|acme|northwind|lumen|nimbus|apex|zenith|vertex)\b`),
	tell("text pasted from a conversation or a template", `certainly!|i hope this helps|\[[^\]]*\]|\{\{|\*\*`),
	tell("a proof figure nobody measured; use a figure the mock gives", `\b(\d+x (faster|better|more)|\d{1,3}(,\d{3})+\+? (teams|customers|users|companies))\b`),
}

func copyTellOf(s string) string {
	for _, t := range copyTells {
		if t.re.MatchString(s) {
			return t.reason
		}
	}
	return ""
}
