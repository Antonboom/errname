package analyzer

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

type localErrorsPattern string

const (
	suffix localErrorsPattern = "suffix"
	prefix localErrorsPattern = "prefix"
)

func (p *localErrorsPattern) String() string { return string(*p) }

func (p *localErrorsPattern) Set(value string) error {
	switch pattern := localErrorsPattern(value); pattern {
	case suffix, prefix:
		*p = pattern
		return nil
	default:
		return fmt.Errorf("unknown local error pattern %q, expected suffix or prefix", value)
	}
}

// New returns new errname analyzer.
func New() *analysis.Analyzer {
	var includeLocalScopes bool
	pattern := suffix
	a := &analysis.Analyzer{
		Name: "errname",
		Doc:  "Checks that sentinel errors are prefixed with the `Err` and error types are suffixed with the `Error`.",
		Run: func(pass *analysis.Pass) (any, error) {
			return checker{pass: pass, pattern: pattern}.run(includeLocalScopes)
		},
		Requires: []*analysis.Analyzer{inspect.Analyzer},
	}
	a.Flags.BoolVar(&includeLocalScopes, "include-local-scopes", false,
		"also check local error variables, constants, and types")
	a.Flags.Var(&pattern, "local-errors-pattern",
		"local error names with -include-local-scopes (suffix for varErr, prefix for errVar)")
	return a
}

type checker struct {
	pass    *analysis.Pass
	pattern localErrorsPattern
}

func (ch checker) run(includeLocalScopes bool) (any, error) {
	insp := ch.pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)

	insp.Root().Inspect([]ast.Node{
		(*ast.TypeSpec)(nil),
		(*ast.ValueSpec)(nil),
		(*ast.FuncDecl)(nil),
		(*ast.FuncLit)(nil),
		(*ast.AssignStmt)(nil),
		(*ast.RangeStmt)(nil),
		(*ast.TypeSwitchStmt)(nil),
	}, func(c inspector.Cursor) bool {
		switch v := c.Node().(type) {
		case *ast.ValueSpec:
			for _, name := range v.Names {
				ch.checkValue(ch.pass.TypesInfo.Defs[name])
			}
		case *ast.TypeSpec:
			ch.checkType(v)
		case *ast.FuncDecl:
			if includeLocalScopes {
				ch.checkFieldLists(v.Recv, v.Type.Params, v.Type.Results)
			}
		case *ast.FuncLit:
			if includeLocalScopes {
				ch.checkFieldLists(v.Type.Params, v.Type.Results)
			}
		case *ast.AssignStmt:
			if v.Tok == token.DEFINE {
				ch.checkShortDecl(v.Lhs...)
			}
		case *ast.RangeStmt:
			if v.Tok == token.DEFINE {
				ch.checkShortDecl(v.Key, v.Value)
			}
		case *ast.TypeSwitchStmt:
			ch.checkTypeSwitch(v)
		}

		// Function bodies can also occur in declaration initializers.
		return includeLocalScopes
	})

	return nil, nil //nolint:nilnil // Integration interface of analysis.Analyzer.
}

func (ch checker) checkFieldLists(lists ...*ast.FieldList) {
	for _, list := range lists {
		if list == nil {
			continue
		}
		for _, field := range list.List {
			for _, name := range field.Names {
				ch.checkValue(ch.pass.TypesInfo.Defs[name])
			}
		}
	}
}

func (ch checker) checkShortDecl(lhs ...ast.Expr) {
	for _, expr := range lhs {
		if id, ok := expr.(*ast.Ident); ok {
			// Defs excludes variables reused in a short declaration.
			ch.checkValue(ch.pass.TypesInfo.Defs[id])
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

	kind := "local"
	pattern := ch.pattern
	if obj.Parent() == ch.pass.Pkg.Scope() {
		kind = "sentinel"
		pattern = prefix
	}
	if pattern.isValid(obj.Name()) {
		return false
	}
	reportAboutErrorValue(ch.pass, obj.Pos(), obj.Name(), kind, pattern)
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
	_, array := underlying.(*types.Array)
	_, slice := underlying.(*types.Slice)
	if (array || slice) && (obj.Parent() == ch.pass.Pkg.Scope() || ch.pattern == suffix) {
		if !isValidErrorArrayTypeName(name) {
			reportAboutArrayErrorType(ch.pass, spec.Pos(), name)
		}
	} else if !isValidErrorTypeName(name) {
		reportAboutErrorType(ch.pass, spec.Pos(), name)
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

func reportAboutErrorValue(pass *analysis.Pass, pos token.Pos, varName, kind string, pattern localErrorsPattern) {
	var form string
	exported := token.IsExported(varName)
	switch {
	case pattern == suffix && exported:
		form = "XxxErr"
	case pattern == suffix:
		form = "xxxErr"
	case exported:
		form = "ErrXxx"
	default:
		form = "errXxx"
	}
	pass.Reportf(pos, "the %s error name `%s` should conform to the `%s` format", kind, varName, form)
}
