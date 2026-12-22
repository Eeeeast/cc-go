package codegen

import (
	"testing"

	"github.com/stretchr/testify/require"

	"compiler/internal/ast"
	"compiler/internal/lex"
	"compiler/internal/parser"
	"compiler/internal/sema"
	"compiler/internal/vm"
)

func parseAST(t *testing.T, src string) *ast.Program {
	t.Helper()
	p, err := parser.New(lex.NewLexer(src, "test"))
	require.NoError(t, err)
	prog, err := p.ParseProgram()
	require.NoError(t, err)
	return prog
}

func analyze(t *testing.T, src string) (*ast.Program, *sema.Result) {
	t.Helper()
	prog := parseAST(t, src)
	semRes, err := sema.Analyze(prog)
	require.NoError(t, err)
	return prog, semRes
}

func gen(t *testing.T, src string) *vm.Program {
	t.Helper()
	prog, semRes := analyze(t, src)
	code, err := Generate(prog, semRes)
	require.NoError(t, err)
	return code
}

func opcodes(code []vm.Instruction) []vm.OpCode {
	out := make([]vm.OpCode, len(code))
	for i, ins := range code {
		out[i] = ins.Op
	}
	return out
}

func TestGenerateEmpty(t *testing.T) {
	prog := gen(t, "func main() {}")
	require.Equal(t, []vm.OpCode{vm.OpCall, vm.OpHalt, vm.OpReturn}, opcodes(prog.Code))
	require.Equal(t, 0, prog.NumGlobals)
	require.Len(t, prog.Functions, 1)
	require.Equal(t, "main", prog.Functions[0].Name)
	require.Equal(t, 2, prog.Functions[0].Addr)
	require.Equal(t, 0, prog.Functions[0].Arity)
	require.Equal(t, 0, prog.Functions[0].NumLocals)
}

func TestGeneratePrintln(t *testing.T) {
	prog := gen(t, "func main() { fmt.Println(1); }")
	require.Equal(t, []vm.OpCode{
		vm.OpCall, vm.OpHalt,
		vm.OpPushInt, vm.OpCallPrintln,
		vm.OpReturn,
	}, opcodes(prog.Code))
}

func TestGenerateExpressionStatement(t *testing.T) {
	prog := gen(t, "func main() { 1 + 2; }")
	require.Equal(t, []vm.OpCode{
		vm.OpCall, vm.OpHalt,
		vm.OpPushInt, vm.OpPushInt, vm.OpAdd, vm.OpPop,
		vm.OpReturn,
	}, opcodes(prog.Code))
}

func TestGenerateArithmetic(t *testing.T) {
	cases := []struct {
		name   string
		expr   string
		middle []vm.OpCode
	}{
		{"add", "1 + 2", []vm.OpCode{vm.OpPushInt, vm.OpPushInt, vm.OpAdd}},
		{"sub", "1 - 2", []vm.OpCode{vm.OpPushInt, vm.OpPushInt, vm.OpSub}},
		{"mul", "2 * 3", []vm.OpCode{vm.OpPushInt, vm.OpPushInt, vm.OpMul}},
		{"div", "6 / 2", []vm.OpCode{vm.OpPushInt, vm.OpPushInt, vm.OpDiv}},
		{"mod", "7 % 2", []vm.OpCode{vm.OpPushInt, vm.OpPushInt, vm.OpMod}},
		{"neg", "-5", []vm.OpCode{vm.OpPushInt, vm.OpNeg}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			src := "func main() { " + c.expr + "; }"
			prog := gen(t, src)
			want := append([]vm.OpCode{vm.OpCall, vm.OpHalt}, c.middle...)
			want = append(want, vm.OpPop, vm.OpReturn)
			require.Equal(t, want, opcodes(prog.Code))
		})
	}
}

func TestGeneratePrecedence(t *testing.T) {
	prog := gen(t, "func main() { 1 + 2 * 3; }")
	require.Equal(t, []vm.OpCode{
		vm.OpCall, vm.OpHalt,
		vm.OpPushInt, vm.OpPushInt, vm.OpPushInt, vm.OpMul, vm.OpAdd, vm.OpPop,
		vm.OpReturn,
	}, opcodes(prog.Code))
}

func TestGenerateGlobalVar(t *testing.T) {
	t.Run("with init", func(t *testing.T) {
		prog := gen(t, "var g int = 5; func main() {}")
		require.Equal(t, 1, prog.NumGlobals)
		require.Equal(t, []vm.OpCode{
			vm.OpPushInt, vm.OpStoreGlobal,
			vm.OpCall, vm.OpHalt,
			vm.OpReturn,
		}, opcodes(prog.Code))
	})

	t.Run("without init", func(t *testing.T) {
		prog := gen(t, "var g int; func main() {}")
		require.Equal(t, 1, prog.NumGlobals)
		require.Equal(t, []vm.OpCode{
			vm.OpPushDefault, vm.OpStoreGlobal,
			vm.OpCall, vm.OpHalt,
			vm.OpReturn,
		}, opcodes(prog.Code))
	})

	t.Run("load in main", func(t *testing.T) {
		prog := gen(t, "var g int = 5; func main() { fmt.Println(g); }")
		require.Equal(t, []vm.OpCode{
			vm.OpPushInt, vm.OpStoreGlobal,
			vm.OpCall, vm.OpHalt,
			vm.OpLoadGlobal, vm.OpCallPrintln,
			vm.OpReturn,
		}, opcodes(prog.Code))
	})

	t.Run("store in main", func(t *testing.T) {
		prog := gen(t, "var g int; func main() { g = 10; }")
		require.Equal(t, []vm.OpCode{
			vm.OpPushDefault, vm.OpStoreGlobal,
			vm.OpCall, vm.OpHalt,
			vm.OpPushInt, vm.OpStoreGlobal,
			vm.OpReturn,
		}, opcodes(prog.Code))
	})
}

func TestGenerateLocalVar(t *testing.T) {
	prog := gen(t, "func main() { var x int = 5; fmt.Println(x); }")
	require.Equal(t, []vm.OpCode{
		vm.OpCall, vm.OpHalt,
		vm.OpPushInt, vm.OpStoreLocal,
		vm.OpLoadLocal, vm.OpCallPrintln,
		vm.OpReturn,
	}, opcodes(prog.Code))
	require.Equal(t, 1, prog.Functions[0].NumLocals)
}

func TestGenerateAssignment(t *testing.T) {
	prog := gen(t, "func main() { var x int; x = 10; }")
	require.Equal(t, []vm.OpCode{
		vm.OpCall, vm.OpHalt,
		vm.OpPushDefault, vm.OpStoreLocal,
		vm.OpPushInt, vm.OpStoreLocal,
		vm.OpReturn,
	}, opcodes(prog.Code))
}

func TestGenerateShadowing(t *testing.T) {
	prog := gen(t, "func main() { var x int = 1; { var x int = 2; fmt.Println(x); } fmt.Println(x); }")
	require.Equal(t, 2, prog.Functions[0].NumLocals)
	require.Equal(t, []vm.OpCode{
		vm.OpCall, vm.OpHalt,
		vm.OpPushInt, vm.OpStoreLocal,
		vm.OpPushInt, vm.OpStoreLocal,
		vm.OpLoadLocal, vm.OpCallPrintln,
		vm.OpLoadLocal, vm.OpCallPrintln,
		vm.OpReturn,
	}, opcodes(prog.Code))
}

func TestGenerateFuncCall(t *testing.T) {
	prog := gen(t, "func add(a int, b int) int { return a + b; } func main() { fmt.Println(add(1, 2)); }")
	require.Len(t, prog.Functions, 2)
	require.Equal(t, "add", prog.Functions[0].Name)
	require.Equal(t, 2, prog.Functions[0].Addr)
	require.Equal(t, 2, prog.Functions[0].Arity)
	require.Equal(t, 2, prog.Functions[0].NumLocals)
	require.Equal(t, "main", prog.Functions[1].Name)
	require.Equal(t, 6, prog.Functions[1].Addr)
	require.Equal(t, []vm.OpCode{
		vm.OpCall, vm.OpHalt,
		vm.OpLoadLocal, vm.OpLoadLocal, vm.OpAdd, vm.OpReturnVal,
		vm.OpPushInt, vm.OpPushInt, vm.OpCall, vm.OpCallPrintln, vm.OpReturn,
	}, opcodes(prog.Code))
}

func TestGenerateReturnVoid(t *testing.T) {
	prog := gen(t, "func f() { return; } func main() { f(); }")
	require.Equal(t, []vm.OpCode{
		vm.OpCall, vm.OpHalt,
		vm.OpReturn, vm.OpReturn,
		vm.OpCall, vm.OpReturn,
	}, opcodes(prog.Code))
}

func TestGenerateVoidNoExplicitReturn(t *testing.T) {
	prog := gen(t, "func f() { fmt.Println(1); } func main() { f(); }")
	require.Equal(t, []vm.OpCode{
		vm.OpCall, vm.OpHalt,
		vm.OpPushInt, vm.OpCallPrintln, vm.OpReturn,
		vm.OpCall, vm.OpReturn,
	}, opcodes(prog.Code))
}

func TestGenerateParenVoidCall(t *testing.T) {
	prog := gen(t, "func f() { fmt.Println(1); } func main() { (f()); (fmt.Println(2)); }")
	require.Equal(t, []vm.OpCode{
		vm.OpCall, vm.OpHalt,
		vm.OpPushInt, vm.OpCallPrintln, vm.OpReturn,
		vm.OpCall, vm.OpPushInt, vm.OpCallPrintln, vm.OpReturn,
	}, opcodes(prog.Code))
}

func TestGenerateBuiltins(t *testing.T) {
	cases := []struct {
		name   string
		src    string
		middle []vm.OpCode
	}{
		{"println", "func main() { fmt.Println(1); }", []vm.OpCode{vm.OpPushInt, vm.OpCallPrintln}},
		{"readint", "func main() { fmt.Println(fmt.ReadInt()); }", []vm.OpCode{vm.OpCallReadInt, vm.OpCallPrintln}},
		{"abs", "func main() { fmt.Println(abs(1)); }", []vm.OpCode{vm.OpPushInt, vm.OpCallAbs, vm.OpCallPrintln}},
		{"min two", "func main() { fmt.Println(min(1, 2)); }", []vm.OpCode{vm.OpPushInt, vm.OpPushInt, vm.OpCallMin, vm.OpCallPrintln}},
		{"min three", "func main() { fmt.Println(min(1, 2, 3)); }", []vm.OpCode{vm.OpPushInt, vm.OpPushInt, vm.OpPushInt, vm.OpCallMin, vm.OpCallPrintln}},
		{"max two", "func main() { fmt.Println(max(1, 2)); }", []vm.OpCode{vm.OpPushInt, vm.OpPushInt, vm.OpCallMax, vm.OpCallPrintln}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			prog := gen(t, c.src)
			want := []vm.OpCode{vm.OpCall, vm.OpHalt}
			want = append(want, c.middle...)
			want = append(want, vm.OpReturn)
			require.Equal(t, want, opcodes(prog.Code))
		})
	}
}

func TestGenerateMinArgc(t *testing.T) {
	prog := gen(t, "func main() { min(1, 2, 3, 4); }")
	found := false
	for _, ins := range prog.Code {
		if ins.Op == vm.OpCallMin {
			require.Equal(t, int64(4), ins.Arg)
			found = true
		}
	}
	require.True(t, found)
}

func TestGenerateBoolLiteral(t *testing.T) {
	prog := gen(t, "func main() { fmt.Println(true); }")
	require.Equal(t, []vm.OpCode{
		vm.OpCall, vm.OpHalt,
		vm.OpPushBool, vm.OpCallPrintln,
		vm.OpReturn,
	}, opcodes(prog.Code))
}

func TestGenerateShortCircuitAnd(t *testing.T) {
	prog := gen(t, "func main() { fmt.Println(true && false); }")
	require.Equal(t, []vm.OpCode{
		vm.OpCall, vm.OpHalt,
		vm.OpPushBool, vm.OpDup, vm.OpJumpIfFalse, vm.OpPop, vm.OpPushBool, vm.OpCallPrintln,
		vm.OpReturn,
	}, opcodes(prog.Code))
}

func TestGenerateShortCircuitOr(t *testing.T) {
	prog := gen(t, "func main() { fmt.Println(false || true); }")
	require.Equal(t, []vm.OpCode{
		vm.OpCall, vm.OpHalt,
		vm.OpPushBool, vm.OpDup, vm.OpJumpIfTrue, vm.OpPop, vm.OpPushBool, vm.OpCallPrintln,
		vm.OpReturn,
	}, opcodes(prog.Code))
}

func TestGenerateComparison(t *testing.T) {
	cases := []struct {
		name string
		expr string
		op   vm.OpCode
	}{
		{"eq", "1 == 2", vm.OpEq},
		{"ne", "1 != 2", vm.OpNeq},
		{"lt", "1 < 2", vm.OpLt},
		{"le", "1 <= 2", vm.OpLte},
		{"gt", "1 > 2", vm.OpGt},
		{"ge", "1 >= 2", vm.OpGte},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			prog := gen(t, "func main() { fmt.Println("+c.expr+"); }")
			require.Contains(t, opcodes(prog.Code), c.op)
		})
	}
}

func TestGenerateIfStmt(t *testing.T) {
	prog := gen(t, "func main() { if true { fmt.Println(1); } }")
	require.Contains(t, opcodes(prog.Code), vm.OpJumpIfFalse)
}

func TestGenerateForStmt(t *testing.T) {
	prog := gen(t, "func main() { var i int = 0; for i < 3 { i = i + 1; } }")
	ops := opcodes(prog.Code)
	require.Contains(t, ops, vm.OpJump)
	require.Contains(t, ops, vm.OpJumpIfFalse)
}

func TestGenerateBreakContinue(t *testing.T) {
	prog := gen(t, "func main() { for { break; } for { continue; } }")
	require.GreaterOrEqual(t, countOp(prog.Code, vm.OpJump), 2)
}

func countOp(code []vm.Instruction, op vm.OpCode) int {
	n := 0
	for _, ins := range code {
		if ins.Op == op {
			n++
		}
	}
	return n
}

func TestGenerateFloatLiteral(t *testing.T) {
	prog := gen(t, "func main() { fmt.Println(1.5); }")
	require.Equal(t, []vm.OpCode{
		vm.OpCall, vm.OpHalt,
		vm.OpPushFloat, vm.OpCallPrintln,
		vm.OpReturn,
	}, opcodes(prog.Code))
}

func TestGenerateToFloatToInt(t *testing.T) {
	prog := gen(t, "func main() { fmt.Println(toFloat(toInt(1.5))); }")
	ops := opcodes(prog.Code)
	require.Contains(t, ops, vm.OpCallToInt)
	require.Contains(t, ops, vm.OpCallToFloat)
}

func TestGenerateStrings(t *testing.T) {
	prog := gen(t, `func main() { var s string = "hi" + "!"; fmt.Println(len(s)); fmt.Println(substr(s, 0, 2)); fmt.Println(toString(42)); }`)
	ops := opcodes(prog.Code)
	require.Contains(t, ops, vm.OpPushString)
	require.Contains(t, ops, vm.OpCallLen)
	require.Contains(t, ops, vm.OpCallSubstr)
	require.Contains(t, ops, vm.OpCallToString)
	require.Contains(t, prog.Strings, "hi")
	require.Contains(t, prog.Strings, "!")
	require.Contains(t, ops, vm.OpAdd)
}

func TestGenerateArrays(t *testing.T) {
	prog := gen(t, `type Ints []int; func main() { var a Ints = Ints{1, 2}; var b []int = make([]int, 3); b[0] = a[1]; b = append(b, 9); }`)
	ops := opcodes(prog.Code)
	require.Contains(t, ops, vm.OpNewArray)
	require.Contains(t, ops, vm.OpMakeArray)
	require.Contains(t, ops, vm.OpIndexGet)
	require.Contains(t, ops, vm.OpIndexSet)
	require.Contains(t, ops, vm.OpCallAppend)
}

func TestGenerateAssociativity(t *testing.T) {
	prog := gen(t, "func main() { 1 - 2 - 3; }")
	require.Equal(t, []vm.OpCode{
		vm.OpCall, vm.OpHalt,
		vm.OpPushInt, vm.OpPushInt, vm.OpSub, vm.OpPushInt, vm.OpSub, vm.OpPop,
		vm.OpReturn,
	}, opcodes(prog.Code))
}
