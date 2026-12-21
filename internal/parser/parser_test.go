package parser

import (
	"testing"

	"github.com/stretchr/testify/require"

	"compiler/internal/ast"
	"compiler/internal/lex"
)

func parse(t *testing.T, src string) *ast.Program {
	t.Helper()
	p, err := New(lex.NewLexer(src, "test"))
	require.NoError(t, err)
	prog, err := p.ParseProgram()
	require.NoError(t, err)
	return prog
}

func parseErr(t *testing.T, src string) {
	t.Helper()
	p, err := New(lex.NewLexer(src, "test"))
	if err != nil {
		return
	}
	_, err = p.ParseProgram()
	require.Error(t, err)
}

func asFunc(t *testing.T, d ast.Decl) *ast.FuncDecl {
	t.Helper()
	fn, ok := d.(*ast.FuncDecl)
	require.True(t, ok, "expected FuncDecl, got %T", d)
	return fn
}

func asVar(t *testing.T, d ast.Decl) *ast.VarDecl {
	t.Helper()
	v, ok := d.(*ast.VarDecl)
	require.True(t, ok, "expected VarDecl, got %T", d)
	return v
}

func TestProgram(t *testing.T) {
	t.Run("empty", func(t *testing.T) {
		prog := parse(t, "")
		require.Empty(t, prog.Decls)
	})

	t.Run("main only", func(t *testing.T) {
		prog := parse(t, "func main() {}")
		require.Len(t, prog.Decls, 1)
		fn := asFunc(t, prog.Decls[0])
		require.Equal(t, "main", fn.Name)
		require.Empty(t, fn.Params)
		require.Nil(t, fn.ReturnType)
		require.NotNil(t, fn.Body)
		require.Empty(t, fn.Body.Stmts)
	})

	t.Run("global var then func", func(t *testing.T) {
		prog := parse(t, "var g int = 1; func main() {}")
		require.Len(t, prog.Decls, 2)
		v := asVar(t, prog.Decls[0])
		require.Equal(t, "g", v.Name)
		require.Equal(t, "int", v.Type.String())
		require.NotNil(t, v.Init)
		fn := asFunc(t, prog.Decls[1])
		require.Equal(t, "main", fn.Name)
	})

	t.Run("multiple funcs", func(t *testing.T) {
		prog := parse(t, "func a() {} func b() {} func main() {}")
		require.Len(t, prog.Decls, 3)
	})
}

func TestGlobalVar(t *testing.T) {
	t.Run("without init", func(t *testing.T) {
		v := asVar(t, parse(t, "var g int;").Decls[0])
		require.Nil(t, v.Init)
	})

	t.Run("literal init", func(t *testing.T) {
		v := asVar(t, parse(t, "var g int = 5;").Decls[0])
		lit, ok := v.Init.(*ast.IntLiteral)
		require.True(t, ok)
		require.Equal(t, int64(5), lit.Value)
	})

	t.Run("arithmetic init", func(t *testing.T) {
		v := asVar(t, parse(t, "var g int = 1 + 2 * 3;").Decls[0])
		bin, ok := v.Init.(*ast.BinaryExpr)
		require.True(t, ok)
		require.Equal(t, lex.TokenPlus, bin.Op)
		require.IsType(t, &ast.IntLiteral{}, bin.Left)
		right, ok := bin.Right.(*ast.BinaryExpr)
		require.True(t, ok)
		require.Equal(t, lex.TokenStar, right.Op)
	})

	t.Run("unary minus init", func(t *testing.T) {
		v := asVar(t, parse(t, "var g int = -5;").Decls[0])
		un, ok := v.Init.(*ast.UnaryExpr)
		require.True(t, ok)
		require.Equal(t, lex.TokenMinus, un.Op)
	})

	t.Run("parens init", func(t *testing.T) {
		v := asVar(t, parse(t, "var g int = (1 + 2) * 3;").Decls[0])
		bin, ok := v.Init.(*ast.BinaryExpr)
		require.True(t, ok)
		require.Equal(t, lex.TokenStar, bin.Op)
		inner, ok := bin.Left.(*ast.BinaryExpr)
		require.True(t, ok)
		require.Equal(t, lex.TokenPlus, inner.Op)
	})

	t.Run("nested parens init", func(t *testing.T) {
		v := asVar(t, parse(t, "var g int = ((1));").Decls[0])
		lit, ok := v.Init.(*ast.IntLiteral)
		require.True(t, ok)
		require.Equal(t, int64(1), lit.Value)
	})
}

func TestFuncDecl(t *testing.T) {
	t.Run("no params no return", func(t *testing.T) {
		fn := asFunc(t, parse(t, "func main() {}").Decls[0])
		require.Empty(t, fn.Params)
		require.Nil(t, fn.ReturnType)
	})

	t.Run("with return type", func(t *testing.T) {
		fn := asFunc(t, parse(t, "func f() int { return 1; }").Decls[0])
		require.Equal(t, "int", fn.ReturnType.String())
		require.Len(t, fn.Body.Stmts, 1)
		_, ok := fn.Body.Stmts[0].(*ast.ReturnStmt)
		require.True(t, ok)
	})

	t.Run("with params", func(t *testing.T) {
		fn := asFunc(t, parse(t, "func add(a int, b int) int { return a + b; }").Decls[0])
		require.Len(t, fn.Params, 2)
		require.Equal(t, "a", fn.Params[0].Name)
		require.Equal(t, "int", fn.Params[0].Type.String())
		require.Equal(t, "b", fn.Params[1].Name)
	})

	t.Run("empty param list", func(t *testing.T) {
		fn := asFunc(t, parse(t, "func f() int { return 0; }").Decls[0])
		require.Empty(t, fn.Params)
	})

	t.Run("bad type", func(t *testing.T) {
		parseErr(t, "func f(x 123) {}")
	})
}

func TestStatements(t *testing.T) {
	t.Run("local var", func(t *testing.T) {
		fn := asFunc(t, parse(t, "func main() { var x int = 5; }").Decls[0])
		require.Len(t, fn.Body.Stmts, 1)
		v, ok := fn.Body.Stmts[0].(*ast.VarDecl)
		require.True(t, ok)
		require.Equal(t, "x", v.Name)
		require.NotNil(t, v.Init)
	})

	t.Run("assignment", func(t *testing.T) {
		fn := asFunc(t, parse(t, "func main() { var x int; x = 5; }").Decls[0])
		require.Len(t, fn.Body.Stmts, 2)
		a, ok := fn.Body.Stmts[1].(*ast.AssignStmt)
		require.True(t, ok)
		id, ok := a.Target.(*ast.IdentExpr)
		require.True(t, ok)
		require.Equal(t, "x", id.Name)
	})

	t.Run("assignment with call", func(t *testing.T) {
		fn := asFunc(t, parse(t, "func main() { var x int; x = abs(-5); }").Decls[0])
		a, ok := fn.Body.Stmts[1].(*ast.AssignStmt)
		require.True(t, ok)
		call, ok := a.Value.(*ast.CallExpr)
		require.True(t, ok)
		require.Equal(t, "abs", call.Callee)
	})

	t.Run("return", func(t *testing.T) {
		fn := asFunc(t, parse(t, "func f() int { return 5; }").Decls[0])
		r, ok := fn.Body.Stmts[0].(*ast.ReturnStmt)
		require.True(t, ok)
		require.NotNil(t, r.Value)
	})

	t.Run("bare return", func(t *testing.T) {
		fn := asFunc(t, parse(t, "func f() { return; }").Decls[0])
		r, ok := fn.Body.Stmts[0].(*ast.ReturnStmt)
		require.True(t, ok)
		require.Nil(t, r.Value)
	})

	t.Run("nested block", func(t *testing.T) {
		fn := asFunc(t, parse(t, "func main() { { 1; } }").Decls[0])
		b, ok := fn.Body.Stmts[0].(*ast.BlockStmt)
		require.True(t, ok)
		require.Len(t, b.Stmts, 1)
	})

	t.Run("deeply nested blocks", func(t *testing.T) {
		fn := asFunc(t, parse(t, "func main() { { { 1; } } }").Decls[0])
		outer, ok := fn.Body.Stmts[0].(*ast.BlockStmt)
		require.True(t, ok)
		inner, ok := outer.Stmts[0].(*ast.BlockStmt)
		require.True(t, ok)
		require.Len(t, inner.Stmts, 1)
	})

	t.Run("expr statement", func(t *testing.T) {
		fn := asFunc(t, parse(t, "func main() { 1 + 2; }").Decls[0])
		es, ok := fn.Body.Stmts[0].(*ast.ExprStmt)
		require.True(t, ok)
		require.IsType(t, &ast.BinaryExpr{}, es.Expr)
	})

	t.Run("missing semicolon", func(t *testing.T) {
		parseErr(t, "func main() { 1 + 2 }")
	})
}

func TestExpressions(t *testing.T) {
	t.Run("int literal", func(t *testing.T) {
		fn := asFunc(t, parse(t, "func main() { 0; }").Decls[0])
		es := fn.Body.Stmts[0].(*ast.ExprStmt)
		lit, ok := es.Expr.(*ast.IntLiteral)
		require.True(t, ok)
		require.Equal(t, int64(0), lit.Value)
	})

	t.Run("additive left assoc", func(t *testing.T) {
		fn := asFunc(t, parse(t, "func main() { 1 + 2 - 3; }").Decls[0])
		es := fn.Body.Stmts[0].(*ast.ExprStmt)
		root := es.Expr.(*ast.BinaryExpr)
		require.Equal(t, lex.TokenMinus, root.Op)
		left, ok := root.Left.(*ast.BinaryExpr)
		require.True(t, ok)
		require.Equal(t, lex.TokenPlus, left.Op)
	})

	t.Run("precedence", func(t *testing.T) {
		fn := asFunc(t, parse(t, "func main() { 1 + 2 * 3; }").Decls[0])
		es := fn.Body.Stmts[0].(*ast.ExprStmt)
		root := es.Expr.(*ast.BinaryExpr)
		require.Equal(t, lex.TokenPlus, root.Op)
		right, ok := root.Right.(*ast.BinaryExpr)
		require.True(t, ok)
		require.Equal(t, lex.TokenStar, right.Op)
	})

	t.Run("unary minus", func(t *testing.T) {
		fn := asFunc(t, parse(t, "func main() { -5; }").Decls[0])
		es := fn.Body.Stmts[0].(*ast.ExprStmt)
		un, ok := es.Expr.(*ast.UnaryExpr)
		require.True(t, ok)
		require.Equal(t, lex.TokenMinus, un.Op)
	})

	t.Run("parens", func(t *testing.T) {
		fn := asFunc(t, parse(t, "func main() { (1 + 2) * 3; }").Decls[0])
		es := fn.Body.Stmts[0].(*ast.ExprStmt)
		root := es.Expr.(*ast.BinaryExpr)
		require.Equal(t, lex.TokenStar, root.Op)
		left, ok := root.Left.(*ast.BinaryExpr)
		require.True(t, ok)
		require.Equal(t, lex.TokenPlus, left.Op)
	})

	t.Run("overflow literal", func(t *testing.T) {
		parseErr(t, "func main() { 9223372036854775808; }")
	})
}

func TestCall(t *testing.T) {
	t.Run("no args", func(t *testing.T) {
		fn := asFunc(t, parse(t, "func main() { fmt.ReadInt(); }").Decls[0])
		es := fn.Body.Stmts[0].(*ast.ExprStmt)
		call := es.Expr.(*ast.CallExpr)
		require.Equal(t, "fmt.ReadInt", call.Callee)
		require.Empty(t, call.Args)
	})

	t.Run("one arg", func(t *testing.T) {
		fn := asFunc(t, parse(t, "func main() { abs(1); }").Decls[0])
		es := fn.Body.Stmts[0].(*ast.ExprStmt)
		call := es.Expr.(*ast.CallExpr)
		require.Equal(t, "abs", call.Callee)
		require.Len(t, call.Args, 1)
	})

	t.Run("multiple args", func(t *testing.T) {
		fn := asFunc(t, parse(t, "func main() { min(1, 2, 3); }").Decls[0])
		es := fn.Body.Stmts[0].(*ast.ExprStmt)
		call := es.Expr.(*ast.CallExpr)
		require.Equal(t, "min", call.Callee)
		require.Len(t, call.Args, 3)
	})

	t.Run("nested call", func(t *testing.T) {
		fn := asFunc(t, parse(t, "func main() { abs(min(1, 2)); }").Decls[0])
		es := fn.Body.Stmts[0].(*ast.ExprStmt)
		outer := es.Expr.(*ast.CallExpr)
		require.Equal(t, "abs", outer.Callee)
		require.Len(t, outer.Args, 1)
		inner, ok := outer.Args[0].(*ast.CallExpr)
		require.True(t, ok)
		require.Equal(t, "min", inner.Callee)
	})

	t.Run("user func call", func(t *testing.T) {
		parse(t, "func add(a int, b int) int { return a + b; } func main() { add(1, 2); }")
	})
}

func TestParseErrors(t *testing.T) {
	cases := []struct {
		name string
		src  string
	}{
		{"stray token", "x"},
		{"no func keyword", "main() {}"},
		{"missing lparen", "func main) {}"},
		{"missing rparen", "func main( {}"},
		{"missing lbrace", "func main() 1;"},
		{"missing rbrace", "func main() {"},
		{"extra after body", "func main() {} extra"},
		{"global var no semicolon", "var g int"},
		{"global var no name", "var int = 1;"},
		{"global var no type", "var g = 1;"},
		{"func missing name", "func () {}"},
		{"param missing name", "func f(int) {}"},
		{"param missing type", "func f(x) {}"},
		{"unclosed paren in expr", "func main() { (1; }"},
		{"empty parens", "func main() { (); }"},
		{"binary no right operand", "func main() { 1 + ; }"},
		{"unclosed call", "func main() { abs(1; }"},
		{"assign to call index", "func main() { f()[0] = 1; }"},
		{"assign to array literal index", "func main() { []int{1, 2}[0] = 3; }"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			parseErr(t, c.src)
		})
	}
}

func TestStringsAndArrays(t *testing.T) {
	t.Run("string literal unescape", func(t *testing.T) {
		fn := asFunc(t, parse(t, `func main() { var s string = "a\nb\t\"c\"\\"; }`).Decls[0])
		v := fn.Body.Stmts[0].(*ast.VarDecl)
		require.Equal(t, "string", v.Type.String())
		lit, ok := v.Init.(*ast.StringLiteral)
		require.True(t, ok)
		require.Equal(t, "a\nb\t\"c\"\\", lit.Value)
	})

	t.Run("type decl and array literal", func(t *testing.T) {
		prog := parse(t, "type Ints []int; func main() { var a Ints = Ints{1, 2}; var b []int = []int{}; }")
		require.Len(t, prog.Decls, 2)
		td, ok := prog.Decls[0].(*ast.TypeDecl)
		require.True(t, ok)
		require.Equal(t, "Ints", td.Name)
		require.Equal(t, "[]int", td.Type.String())
	})

	t.Run("make and index assign", func(t *testing.T) {
		fn := asFunc(t, parse(t, "func main() { var m [][]int = make([][]int, 2); m[0][1] = 42; }").Decls[0])
		v := fn.Body.Stmts[0].(*ast.VarDecl)
		require.Equal(t, "[][]int", v.Type.String())
		mk, ok := v.Init.(*ast.MakeExpr)
		require.True(t, ok)
		require.Equal(t, "[][]int", mk.Type.String())
		asgn, ok := fn.Body.Stmts[1].(*ast.AssignStmt)
		require.True(t, ok)
		idx, ok := asgn.Target.(*ast.IndexExpr)
		require.True(t, ok)
		_, ok = idx.Target.(*ast.IndexExpr)
		require.True(t, ok)
	})

	t.Run("if ident block not parsed as brace literal", func(t *testing.T) {
		fn := asFunc(t, parse(t, "func main() { var ok bool = true; if ok { ok = false; } }").Decls[0])
		_, ok := fn.Body.Stmts[1].(*ast.IfStmt)
		require.True(t, ok)
	})
}
