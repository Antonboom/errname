package analyzer

import (
	"go/ast"
	"go/token"
	"go/types"
	"unicode"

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

	insp.Nodes([]ast.Node{
		(*ast.TypeSpec)(nil),
		(*ast.ValueSpec)(nil),
		(*ast.FuncDecl)(nil),
		(*ast.FuncLit)(nil),
		(*ast.AssignStmt)(nil),
		(*ast.RangeStmt)(nil),
	}, func(node ast.Node, push bool) bool {
		if !push {
			return false
		}

		switch v := node.(type) {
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

func checkValue(pass *analysis.Pass, obj types.Object) {
	if obj == nil || !typeImplementsError(obj.Type()) || isValidErrorVarName(obj.Name()) {
		return
	}

	kind := "local"
	if obj.Parent() == pass.Pkg.Scope() {
		kind = "sentinel"
	}
	reportAboutErrorValue(pass, obj.Pos(), obj.Name(), kind)
}

func checkType(pass *analysis.Pass, spec *ast.TypeSpec) {
	tt := pass.TypesInfo.TypeOf(spec.Name)
	// Check the pointer method set to include Error methods with pointer receivers.
	if tt == nil || !typeImplementsError(types.NewPointer(tt)) {
		return
	}

	name := spec.Name.Name
	if _, ok := spec.Type.(*ast.ArrayType); ok {
		if !isValidErrorArrayTypeName(name) {
			reportAboutArrayErrorType(pass, spec.Pos(), name)
		}
	} else if !isValidErrorTypeName(name) {
		reportAboutErrorType(pass, spec.Pos(), name)
	}
}

func reportAboutErrorType(pass *analysis.Pass, typePos token.Pos, typeName string) {
	var form string
	if startsWithLower(typeName) {
		form = "xxxError"
	} else {
		form = "XxxError"
	}

	pass.Reportf(typePos, "the error type name `%s` should conform to the `%s` format", typeName, form)
}

func reportAboutArrayErrorType(pass *analysis.Pass, typePos token.Pos, typeName string) {
	var forms string
	if startsWithLower(typeName) {
		forms = "`xxxErrors` or `xxxError`"
	} else {
		forms = "`XxxErrors` or `XxxError`"
	}

	pass.Reportf(typePos, "the error type name `%s` should conform to the %s format", typeName, forms)
}

func reportAboutErrorValue(pass *analysis.Pass, pos token.Pos, varName, kind string) {
	var form string
	if startsWithLower(varName) {
		form = "errXxx"
	} else {
		form = "ErrXxx"
	}
	pass.Reportf(pos, "the %s error name `%s` should conform to the `%s` format", kind, varName, form)
}

func startsWithLower(n string) bool {
	return unicode.IsLower([]rune(n)[0]) //nolint:gocritic // Source code is Unicode text encoded in UTF-8.
}
