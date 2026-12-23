package analyzer

import (
	"go/ast"
	"go/types"
	"slices"
	"strings"
	"unicode"

	"golang.org/x/tools/go/analysis"
)

var errorIface = types.Universe.Lookup("error").Type().Underlying().(*types.Interface)

func exprImplementsError(pass *analysis.Pass, e ast.Expr) bool {
	return typeImplementsError(pass.TypesInfo.TypeOf(e))
}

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

func isValidErrorVarName(s string) bool {
	if isInitialism(s) {
		return true
	}

	words := split(s)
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
