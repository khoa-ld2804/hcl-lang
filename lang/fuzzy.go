package lang

import (
	"strings"
	"unicode/utf8"
)

// MatchCandidate decides whether a completion candidate's name matches what
// was typed so far. Exact prefix by default; a language server can set it
// to FuzzyMatch.
var MatchCandidate = strings.HasPrefix

// FuzzyMatch reports whether typed starts name and its other characters
// follow in name in the same order (case-sensitive, like the prefix match
// it replaces): "awssqs" matches "aws_sqs_queue", "aws_sqs" still matches
// as before, "sqs" does not (it would match half the provider).
//
// KEY: with prefix matching, an editor that re-requests mid-word ("awssqs")
// gets nothing back, so its own fuzzy filter has nothing to rank. A
// subsequence match returns a superset; the editor still ranks and filters.
func FuzzyMatch(name, typed string) bool {
	if first, size := utf8.DecodeRuneInString(typed); size > 0 && !strings.HasPrefix(name, string(first)) {
		return false
	}
	for len(typed) > 0 {
		r, size := utf8.DecodeRuneInString(typed)
		i := indexRune(name, r)
		if i < 0 {
			return false
		}
		name = name[i+utf8.RuneLen(r):]
		typed = typed[size:]
	}
	return true
}

func indexRune(s string, r rune) int {
	for i, c := range s {
		if c == r {
			return i
		}
	}
	return -1
}
