package analyzer

import (
	"go/ast"
	"go/token"
	"go/types"
	"regexp"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// New returns new errname analyzer.
func New() *analysis.Analyzer {
	var (
		includeLocalErrors bool
		localErrorsPattern regexp.Regexp
	)
	a := &analysis.Analyzer{
		Name: "errname",
		Doc:  "Checks that sentinel errors are prefixed with the `Err` and error types are suffixed with the `Error`.",
		Run: func(pass *analysis.Pass) (any, error) {
			return checker{
				pass:               pass,
				includeLocalErrors: includeLocalErrors,
				localErrorsPattern: &localErrorsPattern,
			}.run()
		},
		Requires: []*analysis.Analyzer{inspect.Analyzer},
	}
	a.Flags.BoolVar(&includeLocalErrors, "include-local-errors", false,
		"also check local error variables, constants, and types")
	a.Flags.TextVar(&localErrorsPattern, "local-errors-pattern", regexp.MustCompile(`^.*\p{Ll}Err$`),
		"regular expression for local error names with -include-local-errors")
	return a
}

type checker struct {
	pass *analysis.Pass

	includeLocalErrors bool
	localErrorsPattern *regexp.Regexp
}

func (ch checker) run() (any, error) {
	insp := ch.pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)

	insp.Root().Inspect([]ast.Node{
		// Package and local declarations.
		(*ast.TypeSpec)(nil),
		(*ast.ValueSpec)(nil),
		// Locals.
		(*ast.AssignStmt)(nil),
		(*ast.FuncDecl)(nil),
		(*ast.FuncLit)(nil),
		(*ast.RangeStmt)(nil),
		(*ast.TypeSwitchStmt)(nil),
	}, func(c inspector.Cursor) bool {
		switch v := c.Node().(type) {
		// Package and local declarations.
		case *ast.TypeSpec:
			ch.checkType(v)
		case *ast.ValueSpec:
			for _, name := range v.Names {
				ch.checkValue(ch.pass.TypesInfo.Defs[name])
			}
		// Locals.
		case *ast.AssignStmt:
			if v.Tok == token.DEFINE {
				ch.checkShortDecl(v.Lhs...)
			}
		case *ast.FuncDecl:
			if ch.includeLocalErrors {
				ch.checkFieldLists(v.Type.Params, v.Type.Results)
			}
		case *ast.FuncLit:
			if ch.includeLocalErrors {
				ch.checkFieldLists(v.Type.Params, v.Type.Results)
			}
		case *ast.RangeStmt:
			if v.Tok == token.DEFINE {
				ch.checkShortDecl(v.Key, v.Value)
			}
		case *ast.TypeSwitchStmt:
			ch.checkTypeSwitch(v)
		}

		// Function bodies can also occur in declaration initializers.
		return ch.includeLocalErrors
	})

	return nil, nil //nolint:nilnil // Integration interface of analysis.Analyzer.
}

func (ch checker) checkShortDecl(lhs ...ast.Expr) {
	for _, expr := range lhs {
		if id, ok := expr.(*ast.Ident); ok {
			// Defs excludes variables reused in a short declaration.
			ch.checkValue(ch.pass.TypesInfo.Defs[id])
		}
	}
}

func (ch checker) checkFieldLists(lists ...*ast.FieldList) {
	for _, list := range lists {
		if nil == list {
			continue
		}
		for _, field := range list.List {
			for _, name := range field.Names {
				ch.checkValue(ch.pass.TypesInfo.Defs[name])
			}
		}
	}
}

func (ch checker) checkTypeSwitch(stmt *ast.TypeSwitchStmt) {
	// Each case has an implicit variable with its own type but the same source name.
	// Report once if any of these variables implements error.
	for _, clause := range stmt.Body.List {
		if ch.checkValue(ch.pass.TypesInfo.Implicits[clause]) {
			return
		}
	}
}

// checkValue reports whether a naming diagnostic was emitted.
func (ch checker) checkValue(obj types.Object) bool {
	if obj == nil || !typeImplementsError(obj.Type()) {
		return false
	}
	name := obj.Name()

	// Sentinel.
	if obj.Parent() == ch.pass.Pkg.Scope() {
		if isValidSentinelErrorName(name) {
			return false
		}
		reportAboutSentinelError(ch.pass, obj.Pos(), name)
		return true
	}

	// Local.
	if isInitialism(name) || ch.localErrorsPattern.MatchString(name) {
		return false
	}
	reportAboutLocalError(ch.pass, obj.Pos(), name, ch.localErrorsPattern)
	return true
}

func (ch checker) checkType(spec *ast.TypeSpec) {
	obj := ch.pass.TypesInfo.Defs[spec.Name]
	if obj == nil {
		return
	}

	tt := types.Unalias(obj.Type())
	underlying := tt.Underlying()
	// A type parameter can be used as a value even if its constraint cannot.
	_, isParam := tt.(*types.TypeParam)
	if iface, ok := underlying.(*types.Interface); ok && !isParam && !iface.IsMethodSet() {
		return
	}

	// Check the pointer method set to include Error methods with pointer receivers.
	if !typeImplementsError(tt) && !typeImplementsError(types.NewPointer(tt)) {
		return
	}

	name := spec.Name.Name
	switch underlying.(type) {
	case *types.Array, *types.Slice:
		if !isValidErrorArrayTypeName(name) {
			reportAboutArrayErrorType(ch.pass, spec.Pos(), name)
		}
	default:
		if !isValidErrorTypeName(name) {
			reportAboutErrorType(ch.pass, spec.Pos(), name)
		}
	}
}

func reportAboutErrorType(pass *analysis.Pass, typePos token.Pos, typeName string) {
	var form string
	if !token.IsExported(typeName) {
		form = "xxxError"
	} else {
		form = "XxxError"
	}

	pass.Reportf(typePos, "the error type name `%s` should conform to the `%s` format", typeName, form)
}

func reportAboutArrayErrorType(pass *analysis.Pass, typePos token.Pos, typeName string) {
	var forms string
	if !token.IsExported(typeName) {
		forms = "`xxxErrors` or `xxxError`"
	} else {
		forms = "`XxxErrors` or `XxxError`"
	}

	pass.Reportf(typePos, "the error type name `%s` should conform to the %s format", typeName, forms)
}

func reportAboutSentinelError(pass *analysis.Pass, pos token.Pos, varName string) {
	form := "errXxx"
	if token.IsExported(varName) {
		form = "ErrXxx"
	}
	pass.Reportf(pos, "the sentinel error name `%s` should conform to the `%s` format", varName, form)
}

func reportAboutLocalError(pass *analysis.Pass, pos token.Pos, varName string, pattern *regexp.Regexp) {
	pass.Reportf(pos, "the local error name `%s` should match the pattern `%s` (check the config)",
		varName, pattern)
}
