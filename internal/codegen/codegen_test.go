package codegen

//
// import (
// 	"testing"
//
// 	"github.com/stretchr/testify/require"
//
// 	"compiler/internal/ast"
// 	"compiler/internal/lex"
// 	"compiler/internal/parser"
// 	"compiler/internal/vm"
// )
//
// func parseAST(t *testing.T, src string) *ast.Program {
// 	t.Helper()
// 	p, err := parser.New(lex.NewLexer(src, "test"))
// 	require.NoError(t, err)
// 	prog, err := p.ParseProgram()
// 	require.NoError(t, err)
// 	return prog
// }
//
// func gen(t *testing.T, src string) *vm.Program {
// 	t.Helper()
// 	code, err := Generate(parseAST(t, src))
// 	require.NoError(t, err)
// 	return code
// }
//
// func genErr(t *testing.T, src string) error {
// 	t.Helper()
// 	_, err := Generate(parseAST(t, src))
// 	require.Error(t, err)
// 	return err
// }
//
// func opcodes(code []vm.Instruction) []vm.OpCode {
// 	out := make([]vm.OpCode, len(code))
// 	for i, ins := range code {
// 		out[i] = ins.Op
// 	}
// 	return out
// }
//
// func TestGenerateEmpty(t *testing.T) {
// 	prog := gen(t, "func main() {}")
// 	require.Equal(t, []vm.OpCode{vm.OpCall, vm.OpHalt, vm.OpReturn}, opcodes(prog.Code))
// 	require.Equal(t, 0, prog.NumGlobals)
// 	require.Len(t, prog.Functions, 1)
// 	require.Equal(t, "main", prog.Functions[0].Name)
// 	require.Equal(t, 2, prog.Functions[0].Addr)
// 	require.Equal(t, 0, prog.Functions[0].Arity)
// 	require.Equal(t, 0, prog.Functions[0].NumLocals)
// }
//
// func TestGeneratePrintln(t *testing.T) {
// 	prog := gen(t, "func main() { fmt.Println(1); }")
// 	require.Equal(t, []vm.OpCode{
// 		vm.OpCall, vm.OpHalt,
// 		vm.OpPush, vm.OpCallPrintln,
// 		vm.OpReturn,
// 	}, opcodes(prog.Code))
// }
//
// func TestGenerateExpressionStatement(t *testing.T) {
// 	prog := gen(t, "func main() { 1 + 2; }")
// 	require.Equal(t, []vm.OpCode{
// 		vm.OpCall, vm.OpHalt,
// 		vm.OpPush, vm.OpPush, vm.OpAdd, vm.OpPop,
// 		vm.OpReturn,
// 	}, opcodes(prog.Code))
// }
//
// func TestGenerateArithmetic(t *testing.T) {
// 	cases := []struct {
// 		name   string
// 		expr   string
// 		middle []vm.OpCode
// 	}{
// 		{"add", "1 + 2", []vm.OpCode{vm.OpPush, vm.OpPush, vm.OpAdd}},
// 		{"sub", "1 - 2", []vm.OpCode{vm.OpPush, vm.OpPush, vm.OpSub}},
// 		{"mul", "2 * 3", []vm.OpCode{vm.OpPush, vm.OpPush, vm.OpMul}},
// 		{"div", "6 / 2", []vm.OpCode{vm.OpPush, vm.OpPush, vm.OpDiv}},
// 		{"mod", "7 % 2", []vm.OpCode{vm.OpPush, vm.OpPush, vm.OpMod}},
// 		{"neg", "-5", []vm.OpCode{vm.OpPush, vm.OpNeg}},
// 	}
// 	for _, c := range cases {
// 		t.Run(c.name, func(t *testing.T) {
// 			src := "func main() { " + c.expr + "; }"
// 			prog := gen(t, src)
// 			want := append([]vm.OpCode{vm.OpCall, vm.OpHalt}, c.middle...)
// 			want = append(want, vm.OpPop, vm.OpReturn)
// 			require.Equal(t, want, opcodes(prog.Code))
// 		})
// 	}
// }
//
// func TestGeneratePrecedence(t *testing.T) {
// 	prog := gen(t, "func main() { 1 + 2 * 3; }")
// 	require.Equal(t, []vm.OpCode{
// 		vm.OpCall, vm.OpHalt,
// 		vm.OpPush, vm.OpPush, vm.OpPush, vm.OpMul, vm.OpAdd, vm.OpPop,
// 		vm.OpReturn,
// 	}, opcodes(prog.Code))
// }
//
// func TestGenerateGlobalVar(t *testing.T) {
// 	t.Run("with init", func(t *testing.T) {
// 		prog := gen(t, "var g int = 5; func main() {}")
// 		require.Equal(t, 1, prog.NumGlobals)
// 		require.Equal(t, []vm.OpCode{
// 			vm.OpPush, vm.OpStoreGlobal,
// 			vm.OpCall, vm.OpHalt,
// 			vm.OpReturn,
// 		}, opcodes(prog.Code))
// 	})
//
// 	t.Run("without init", func(t *testing.T) {
// 		prog := gen(t, "var g int; func main() {}")
// 		require.Equal(t, 1, prog.NumGlobals)
// 		require.Equal(t, []vm.OpCode{
// 			vm.OpCall, vm.OpHalt,
// 			vm.OpReturn,
// 		}, opcodes(prog.Code))
// 	})
//
// 	t.Run("load in main", func(t *testing.T) {
// 		prog := gen(t, "var g int = 5; func main() { fmt.Println(g); }")
// 		require.Equal(t, []vm.OpCode{
// 			vm.OpPush, vm.OpStoreGlobal,
// 			vm.OpCall, vm.OpHalt,
// 			vm.OpLoadGlobal, vm.OpCallPrintln,
// 			vm.OpReturn,
// 		}, opcodes(prog.Code))
// 	})
//
// 	t.Run("store in main", func(t *testing.T) {
// 		prog := gen(t, "var g int; func main() { g = 10; }")
// 		require.Equal(t, []vm.OpCode{
// 			vm.OpCall, vm.OpHalt,
// 			vm.OpPush, vm.OpStoreGlobal,
// 			vm.OpReturn,
// 		}, opcodes(prog.Code))
// 	})
// }
//
// func TestGenerateLocalVar(t *testing.T) {
// 	prog := gen(t, "func main() { var x int = 5; fmt.Println(x); }")
// 	require.Equal(t, []vm.OpCode{
// 		vm.OpCall, vm.OpHalt,
// 		vm.OpPush, vm.OpStoreLocal,
// 		vm.OpLoadLocal, vm.OpCallPrintln,
// 		vm.OpReturn,
// 	}, opcodes(prog.Code))
// 	require.Equal(t, 1, prog.Functions[0].NumLocals)
// }
//
// func TestGenerateAssignment(t *testing.T) {
// 	prog := gen(t, "func main() { var x int; x = 10; }")
// 	require.Equal(t, []vm.OpCode{
// 		vm.OpCall, vm.OpHalt,
// 		vm.OpPush, vm.OpStoreLocal,
// 		vm.OpPush, vm.OpStoreLocal,
// 		vm.OpReturn,
// 	}, opcodes(prog.Code))
// }
//
// func TestGenerateShadowing(t *testing.T) {
// 	prog := gen(t, "func main() { var x int = 1; { var x int = 2; fmt.Println(x); } fmt.Println(x); }")
// 	require.Equal(t, 2, prog.Functions[0].NumLocals)
// 	require.Equal(t, []vm.OpCode{
// 		vm.OpCall, vm.OpHalt,
// 		vm.OpPush, vm.OpStoreLocal,
// 		vm.OpPush, vm.OpStoreLocal,
// 		vm.OpLoadLocal, vm.OpCallPrintln,
// 		vm.OpLoadLocal, vm.OpCallPrintln,
// 		vm.OpReturn,
// 	}, opcodes(prog.Code))
// }
//
// func TestGenerateFuncCall(t *testing.T) {
// 	prog := gen(t, "func add(a int, b int) int { return a + b; } func main() { fmt.Println(add(1, 2)); }")
// 	require.Len(t, prog.Functions, 2)
// 	require.Equal(t, "add", prog.Functions[0].Name)
// 	require.Equal(t, 2, prog.Functions[0].Addr)
// 	require.Equal(t, 2, prog.Functions[0].Arity)
// 	require.Equal(t, 2, prog.Functions[0].NumLocals)
// 	require.Equal(t, "main", prog.Functions[1].Name)
// 	require.Equal(t, 6, prog.Functions[1].Addr)
// 	require.Equal(t, []vm.OpCode{
// 		vm.OpCall, vm.OpHalt,
// 		vm.OpLoadLocal, vm.OpLoadLocal, vm.OpAdd, vm.OpReturnVal,
// 		vm.OpPush, vm.OpPush, vm.OpCall, vm.OpCallPrintln, vm.OpReturn,
// 	}, opcodes(prog.Code))
// }
//
// func TestGenerateReturnVoid(t *testing.T) {
// 	prog := gen(t, "func f() { return; } func main() { f(); }")
// 	require.Equal(t, []vm.OpCode{
// 		vm.OpCall, vm.OpHalt,
// 		vm.OpReturn, vm.OpReturn,
// 		vm.OpCall, vm.OpReturn,
// 	}, opcodes(prog.Code))
// }
//
// func TestGenerateVoidNoExplicitReturn(t *testing.T) {
// 	prog := gen(t, "func f() { fmt.Println(1); } func main() { f(); }")
// 	require.Equal(t, []vm.OpCode{
// 		vm.OpCall, vm.OpHalt,
// 		vm.OpPush, vm.OpCallPrintln, vm.OpReturn,
// 		vm.OpCall, vm.OpReturn,
// 	}, opcodes(prog.Code))
// }
//
// func TestGenerateBuiltins(t *testing.T) {
// 	cases := []struct {
// 		name   string
// 		src    string
// 		middle []vm.OpCode
// 	}{
// 		{"println", "func main() { fmt.Println(1); }", []vm.OpCode{vm.OpPush, vm.OpCallPrintln}},
// 		{"readint", "func main() { fmt.Println(fmt.ReadInt()); }", []vm.OpCode{vm.OpCallReadInt, vm.OpCallPrintln}},
// 		{"abs", "func main() { fmt.Println(abs(1)); }", []vm.OpCode{vm.OpPush, vm.OpCallAbs, vm.OpCallPrintln}},
// 		{"min two", "func main() { fmt.Println(min(1, 2)); }", []vm.OpCode{vm.OpPush, vm.OpPush, vm.OpCallMin, vm.OpCallPrintln}},
// 		{"min three", "func main() { fmt.Println(min(1, 2, 3)); }", []vm.OpCode{vm.OpPush, vm.OpPush, vm.OpPush, vm.OpCallMin, vm.OpCallPrintln}},
// 		{"max two", "func main() { fmt.Println(max(1, 2)); }", []vm.OpCode{vm.OpPush, vm.OpPush, vm.OpCallMax, vm.OpCallPrintln}},
// 	}
// 	for _, c := range cases {
// 		t.Run(c.name, func(t *testing.T) {
// 			prog := gen(t, c.src)
// 			want := []vm.OpCode{vm.OpCall, vm.OpHalt}
// 			want = append(want, c.middle...)
// 			want = append(want, vm.OpReturn)
// 			require.Equal(t, want, opcodes(prog.Code))
// 		})
// 	}
// }
//
// func TestGenerateMinArgc(t *testing.T) {
// 	prog := gen(t, "func main() { min(1, 2, 3, 4); }")
// 	found := false
// 	for _, ins := range prog.Code {
// 		if ins.Op == vm.OpCallMin {
// 			require.Equal(t, int64(4), ins.Arg)
// 			found = true
// 		}
// 	}
// 	require.True(t, found)
// }
//
// func TestGenerateErrors(t *testing.T) {
// 	cases := []struct {
// 		name string
// 		src  string
// 	}{
// 		{"missing main", "func f() {}"},
// 		{"main with params", "func main(x int) {}"},
// 		{"main with return type", "func main() int { return 1; }"},
// 		{"duplicate global var", "var g int; var g int; func main() {}"},
// 		{"duplicate func", "func f() {} func f() {} func main() {}"},
// 		{"var func name clash", "var f int; func f() {} func main() {}"},
// 		{"reserved var name", "var int int; func main() {}"},
// 		{"reserved param name", "func f(int int) {} func main() {}"},
// 		{"explicit main call", "func main() { main(); }"},
// 		{"undeclared var", "func main() { fmt.Println(x); }"},
// 		{"undeclared var assign", "func main() { x = 1; }"},
// 		{"void in expr", "func main() { 1 + fmt.Println(2); }"},
// 		{"void in var init", "func main() { var x int = fmt.Println(1); }"},
// 		{"unknown function", "func main() { foo(1); }"},
// 		{"builtin wrong arity", "func main() { abs(1, 2); }"},
// 		{"user func wrong arity", "func f() {} func main() { f(1); }"},
// 		{"int func missing return", "func f() int { } func main() {}"},
// 		{"void func with return value", "func f() { return 1; } func main() {}"},
// 		{"int func with bare return", "func f() int { return; } func main() {}"},
// 		{"call shadowed func", "func foo() {} func main() { var foo int; foo(); }"},
// 	}
// 	for _, c := range cases {
// 		t.Run(c.name, func(t *testing.T) {
// 			genErr(t, c.src)
// 		})
// 	}
// }
