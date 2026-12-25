package analyzer

import (
	"go/types"
	"slices"
	"strings"
	"unicode"
)

var errorIface = types.Universe.Lookup("error").Type().Underlying().(*types.Interface)

func typeImplementsError(t types.Type) bool {
	return t != nil && types.Implements(t, errorIface)
}

func isValidErrorTypeName(s string) bool {
	if isInitialism(s) {
		return true
	}

	words := split(s)
	return slices.Index(words, "error") == len(words)-1
}

func isValidErrorArrayTypeName(s string) bool {
	if isInitialism(s) {
		return true
	}

	words := split(s)
	last := len(words) - 1
	return (words[last] == "errors" || words[last] == "error") &&
		!slices.Contains(words[:last], "error") &&
		!slices.Contains(words[:last], "errors")
}

func (p localErrorsPattern) isValid(s string) bool {
	if isInitialism(s) {
		return true
	}

	words := split(s)
	if p == prefix {
		return slices.Index(words, "err") == len(words)-1
	}
	return words[0] == "err" && !slices.Contains(words[1:], "err")
}

func isInitialism(s string) bool {
	return strings.ToLower(s) == s || strings.ToUpper(s) == s
}

func split(s string) []string {
	var words []string
	start := 0
	for i, r := range s {
		if i > 0 && unicode.IsUpper(r) {
			words = append(words, strings.ToLower(s[start:i]))
			start = i
		}
	}
	return append(words, strings.ToLower(s[start:]))
}
