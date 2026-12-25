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
		{"varErr", "suffix", true, []string{localSuffix, multiName}},
		{"errVar", "prefix", true, []string{"local", multiName}},
		{"packageOnly", "prefix", false, []string{"regular", multiName}},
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
	if err := a.Flags.Set("local-errors-pattern", "other"); err == nil {
		t.Fatal("expected an error for an unknown pattern")
	}
}
