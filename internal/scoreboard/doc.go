// Package scoreboard measures how much of a change was weighed by a person
// instead of taken from the factory's first suggestion.
//
// Score reads one change (the proposal, requirements and decisions the
// context creator wrote) and counts, per rubric line, whether it holds. The
// result is a list of named failed lines, never a weighted number, so a reader
// sees which line failed. Briefs are scripted requests with a persona that
// answers the product-defining questions the same way every time; Drive plays
// one through the real `t12 ask` intake and Diversity compares the concepts
// that several runs of one open brief came up with.
//
// Changes written before the decision basis existed carry no Basis. Score
// infers it from the person's recorded words: a bare agreement ("yes",
// "sounds good") is a default, anything else was said.
package scoreboard
