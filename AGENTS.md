# Code Review Rules

- Check changes against the error naming conventions and assumptions in [README.md](README.md).
  Preserve the default scope of package-level sentinel errors and error types. Consider
  false positives from local variables, error constructors, and declarations of non-error types.
- Verify that error detection uses Go type information and the predeclared `error` interface.
  Account for value and pointer receiver method sets, embedded types, type aliases, and
  instantiated generic types. Check that import aliases and alternative ways of constructing
  an error do not affect its detection.
- Check that naming rules respect the position and uniqueness of the required prefix or
  suffix, the initialism exception, and the allowed `Error` and `Errors` suffixes for
  arrays and slices. Check the capitalization of diagnostics for exported and unexported
  identifiers.
- Flag unnecessary analyzer complexity. When a change introduces a helper, check its
  responsibility and whether an existing helper covers the same behavior. Review AST
  traversal for scope boundaries, unnecessary repeated traversals, and duplicate diagnostics.
  Check that unusual valid Go declarations and missing type information cannot cause panics.
- Check that tests cover declarations that should produce a diagnostic, valid declarations
  that should pass, and relevant boundary cases. For type-based changes, include import and
  type aliases, embedded types, and generic types with value and pointer receiver methods
  where applicable. Review diagnostic messages and their source positions.
- For changes to identifier validation, check the unit tests in
  [facts_test.go](pkg/analyzer/facts_test.go). Cover exported and unexported names, initialisms,
  Unicode identifiers, and misplaced or repeated prefixes and suffixes.
- Keep fixtures for `analysistest.Run` in `pkg/analyzer/testdata/src` small and compilable.
  Use `// want` comments for expected diagnostics and include examples that produce no diagnostics.
  If an issue-specific regression would clutter shared fixtures, put it in a dedicated
  `issueNN.go` file or package. Register new fixture packages in
  [analyzer_test.go](pkg/analyzer/analyzer_test.go).
- Review any suggested fixes for correctness, including renamed references, name collisions,
  and changes to exported APIs. When fixes are introduced, check the exact transformed output
  using golden files.
