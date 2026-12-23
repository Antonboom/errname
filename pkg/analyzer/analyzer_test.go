package analyzer

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestErrName(t *testing.T) {
	pkgs := []string{
		"regular",
		"multi-name",
		"unusual/errortype",
		"unusual/generics",
		"unusual/newfunc",
	}
	analysistest.Run(t, analysistest.TestData(), New(), pkgs...)
}

func TestIncludeLocalScopes(t *testing.T) {
	a := New()
	if err := a.Flags.Set("include-local-scopes", "true"); err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, analysistest.TestData(), a, "local", "multi-name")
}
