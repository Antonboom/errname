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
	t.Parallel()

	pkgs := []string{
		"regular",
		multiName,
		"unusual/errortype",
		"unusual/generics",
		"unusual/newfunc",
	}
	analysistest.Run(t, analysistest.TestData(), New(), pkgs...)
}

func TestIncludeLocalErrors(t *testing.T) {
	t.Parallel()

	a := New()
	if err := a.Flags.Set("include-local-errors", "true"); err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, analysistest.TestData(), a, localSuffix, multiName)
}

func TestLocalErrorsPattern(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name    string
		pattern string
		pkgs    []string
	}{
		{"suffix", `^.*\p{Ll}Err$`, []string{localSuffix, multiName}},
		{"prefix", `^[eE]rr\p{Lu}.*$`, []string{"local", multiName}},
		{"custom", `^.*\p{Ll}Err(or)?$`, []string{"local-pattern"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			a := New()
			if err := a.Flags.Set("include-local-errors", "true"); err != nil {
				t.Fatal(err)
			}
			if err := a.Flags.Set("local-errors-pattern", tc.pattern); err != nil {
				t.Fatal(err)
			}
			analysistest.Run(t, analysistest.TestData(), a, tc.pkgs...)
		})
	}
}

func TestInvalidLocalErrorsPattern(t *testing.T) {
	t.Parallel()

	a := New()
	if err := a.Flags.Set("include-local-errors", "true"); err != nil {
		t.Fatal(err)
	}
	if err := a.Flags.Set("local-errors-pattern", "["); err == nil {
		t.Fatal("expected an error for an invalid regular expression")
	}
}
