package analyzer

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

const (
	multiName   = "multi-name"
	localSuffix = "local-suffix"
)

func TestErrName(t *testing.T) {
	pkgs := []string{
		"regular",
		multiName,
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
	analysistest.Run(t, analysistest.TestData(), a, localSuffix, multiName)
}

func TestLocalErrorsPattern(t *testing.T) {
	for _, tc := range []struct {
		name    string
		pattern string
		locals  bool
		pkgs    []string
	}{
		{"suffix", `^.*\p{Ll}Err$`, true, []string{localSuffix, multiName}},
		{"prefix", `^[eE]rr\p{Lu}.*$`, true, []string{"local", multiName}},
		{"custom", `^.*\p{Ll}Err(or)?$`, true, []string{"local-pattern"}},
		{"packageOnly", `^err\p{Lu}.*$`, false, []string{"regular", multiName}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := New()
			if err := a.Flags.Set("local-errors-pattern", tc.pattern); err != nil {
				t.Fatal(err)
			}
			if tc.locals {
				if err := a.Flags.Set("include-local-scopes", "true"); err != nil {
					t.Fatal(err)
				}
			}
			analysistest.Run(t, analysistest.TestData(), a, tc.pkgs...)
		})
	}
}

func TestInvalidLocalErrorsPattern(t *testing.T) {
	a := New()
	if err := a.Flags.Set("local-errors-pattern", "["); err == nil {
		t.Fatal("expected an error for an invalid regular expression")
	}
}
