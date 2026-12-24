package analyzer

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// New returns new errname analyzer.
func New() *analysis.Analyzer {
	var includeLocalScopes bool
	a := &analysis.Analyzer{
		Name: "errname",
		Doc:  "Checks that sentinel errors are prefixed with the `Err` and error types are suffixed with the `Error`.",
		Run: func(pass *analysis.Pass) (any, error) {
			return run(pass, includeLocalScopes)
		},
		Requires: []*analysis.Analyzer{inspect.Analyzer},
	}
	a.Flags.BoolVar(&includeLocalScopes, "include-local-scopes", false,
		"also check local error variables, constants, and types")
	return a
}

func run(pass *analysis.Pass, includeLocalScopes bool) (any, error) {
	insp := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)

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
				checkValue(pass, pass.TypesInfo.Defs[name])
			}
		case *ast.TypeSpec:
			checkType(pass, v)
		case *ast.FuncDecl:
			if includeLocalScopes {
				checkFieldLists(pass, v.Recv, v.Type.Params, v.Type.Results)
			}
		case *ast.FuncLit:
			if includeLocalScopes {
				checkFieldLists(pass, v.Type.Params, v.Type.Results)
			}
		case *ast.AssignStmt:
			if v.Tok == token.DEFINE {
				checkShortDecl(pass, v.Lhs...)
			}
		case *ast.RangeStmt:
			if v.Tok == token.DEFINE {
				checkShortDecl(pass, v.Key, v.Value)
			}
		case *ast.TypeSwitchStmt:
			checkTypeSwitch(pass, v)
		}

		// Function bodies can also occur in declaration initializers.
		return includeLocalScopes
	})

	return nil, nil //nolint:nilnil // Integration interface of analysis.Analyzer.
}

func checkFieldLists(pass *analysis.Pass, lists ...*ast.FieldList) {
	for _, list := range lists {
		if list == nil {
			continue
		}
		for _, field := range list.List {
			for _, name := range field.Names {
				checkValue(pass, pass.TypesInfo.Defs[name])
			}
		}
	}
}

func checkShortDecl(pass *analysis.Pass, lhs ...ast.Expr) {
	for _, expr := range lhs {
		if id, ok := expr.(*ast.Ident); ok {
			// Defs excludes variables reused in a short declaration.
			checkValue(pass, pass.TypesInfo.Defs[id])
		}
	}
}

func checkTypeSwitch(pass *analysis.Pass, stmt *ast.TypeSwitchStmt) {
	// Each case has an implicit variable with its own type but the same source name.
	// Report once if any of these variables implements error.
	for _, clause := range stmt.Body.List {
		if checkValue(pass, pass.TypesInfo.Implicits[clause]) {
			return
		}
	}
}

// checkValue reports whether a naming diagnostic was emitted.
func checkValue(pass *analysis.Pass, obj types.Object) bool {
	if obj == nil || !typeImplementsError(obj.Type()) || isValidErrorVarName(obj.Name()) {
		return false
	}

	kind := "local"
	if obj.Parent() == pass.Pkg.Scope() {
		kind = "sentinel"
	}
	reportAboutErrorValue(pass, obj.Pos(), obj.Name(), kind)
	return true
}

func checkType(pass *analysis.Pass, spec *ast.TypeSpec) {
	tt := types.Unalias(pass.TypesInfo.TypeOf(spec.Name))
	if tt == nil {
		return
	}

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
			reportAboutArrayErrorType(pass, spec.Pos(), name)
		}
	default:
		if !isValidErrorTypeName(name) {
			reportAboutErrorType(pass, spec.Pos(), name)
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

func reportAboutErrorValue(pass *analysis.Pass, pos token.Pos, varName, kind string) {
	var form string
	if !token.IsExported(varName) {
		form = "errXxx"
	} else {
		form = "ErrXxx"
	}
	pass.Reportf(pos, "the %s error name `%s` should conform to the `%s` format", kind, varName, form)
}
