package vm

import (
	"math"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"compiler/internal/lex"
)

func p() lex.SrcPos { return lex.NewSrcPos("test", 1, 1) }

func ins(op OpCode, arg int64) Instruction {
	return Instruction{Op: op, Arg: arg, Pos: p()}
}

func insInt(v int64) Instruction {
	return Instruction{Op: OpPushInt, Arg: v, Pos: p()}
}

func insFloat(v float64) Instruction {
	return Instruction{Op: OpPushFloat, Arg: int64(math.Float64bits(v)), Pos: p()}
}

func insBool(v bool) Instruction {
	var arg int64
	if v {
		arg = 1
	}
	return Instruction{Op: OpPushBool, Arg: arg, Pos: p()}
}

func run(t *testing.T, code []Instruction, input string) (string, error) {
	t.Helper()
	return runProg(t, &Program{Code: code}, input)
}

func runProg(t *testing.T, prog *Program, input string) (string, error) {
	t.Helper()
	var out strings.Builder
	err := New(strings.NewReader(input), &out).Run(prog)
	return out.String(), err
}

func TestPushPop(t *testing.T) {
	_, err := run(t, []Instruction{insInt(42), ins(OpPop, 0)}, "")
	require.NoError(t, err)
}

func TestPushFloat(t *testing.T) {
	code := []Instruction{insFloat(3.5), ins(OpCallPrintln, 0)}
	out, err := run(t, code, "")
	require.NoError(t, err)
	require.Equal(t, "3.5\n", out)
}

func TestPushBool(t *testing.T) {
	code := []Instruction{insBool(true), ins(OpCallPrintln, 0), insBool(false), ins(OpCallPrintln, 0)}
	out, err := run(t, code, "")
	require.NoError(t, err)
	require.Equal(t, "true\nfalse\n", out)
}

func TestPopUnderflow(t *testing.T) {
	_, err := run(t, []Instruction{ins(OpPop, 0)}, "")
	require.ErrorContains(t, err, "stack underflow")
}

func TestDup(t *testing.T) {
	code := []Instruction{insInt(7), ins(OpDup, 0), ins(OpCallPrintln, 0), ins(OpCallPrintln, 0)}
	out, err := run(t, code, "")
	require.NoError(t, err)
	require.Equal(t, "7\n7\n", out)
}

func TestArithmetic(t *testing.T) {
	cases := []struct {
		name string
		op   OpCode
		a, b int64
		want string
	}{
		{"add", OpAdd, 2, 3, "5\n"},
		{"sub", OpSub, 7, 3, "4\n"},
		{"sub neg", OpSub, 3, 7, "-4\n"},
		{"mul", OpMul, 4, 5, "20\n"},
		{"div", OpDiv, 10, 3, "3\n"},
		{"div neg", OpDiv, -7, 2, "-3\n"},
		{"mod", OpMod, 10, 3, "1\n"},
		{"mod neg", OpMod, -7, 2, "-1\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			code := []Instruction{insInt(c.a), insInt(c.b), ins(c.op, 0), ins(OpCallPrintln, 0)}
			out, err := run(t, code, "")
			require.NoError(t, err)
			require.Equal(t, c.want, out)
		})
	}
}

func TestFloatArithmetic(t *testing.T) {
	code := []Instruction{insFloat(1.5), insFloat(2.5), ins(OpAdd, 0), ins(OpCallPrintln, 0)}
	out, err := run(t, code, "")
	require.NoError(t, err)
	require.Equal(t, "4.0\n", out)
}

func TestFloatDivByZero(t *testing.T) {
	code := []Instruction{insFloat(1.0), insFloat(0.0), ins(OpDiv, 0)}
	_, err := run(t, code, "")
	require.ErrorContains(t, err, "division by zero")
}

func TestFloatModUnsupported(t *testing.T) {
	code := []Instruction{insFloat(1.5), insFloat(0.5), ins(OpMod, 0)}
	_, err := run(t, code, "")
	require.ErrorContains(t, err, "unsupported operator")
}

func TestArithmeticErrors(t *testing.T) {
	cases := []struct {
		name string
		op   OpCode
		a, b int64
		msg  string
	}{
		{"div by zero", OpDiv, 1, 0, "division by zero"},
		{"mod by zero", OpMod, 1, 0, "modulo by zero"},
		{"add overflow", OpAdd, 9223372036854775807, 1, "integer overflow in addition"},
		{"sub overflow", OpSub, -9223372036854775808, 1, "integer overflow in subtraction"},
		{"mul overflow", OpMul, 9223372036854775807, 2, "integer overflow in multiplication"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			code := []Instruction{insInt(c.a), insInt(c.b), ins(c.op, 0)}
			_, err := run(t, code, "")
			require.ErrorContains(t, err, c.msg)
		})
	}
}

func TestNeg(t *testing.T) {
	code := []Instruction{insInt(5), ins(OpNeg, 0), ins(OpCallPrintln, 0)}
	out, err := run(t, code, "")
	require.NoError(t, err)
	require.Equal(t, "-5\n", out)
}

func TestNegOverflow(t *testing.T) {
	code := []Instruction{insInt(-9223372036854775808), ins(OpNeg, 0)}
	_, err := run(t, code, "")
	require.ErrorContains(t, err, "integer overflow in unary negation")
}

func TestNot(t *testing.T) {
	code := []Instruction{insBool(true), ins(OpNot, 0), ins(OpCallPrintln, 0)}
	out, err := run(t, code, "")
	require.NoError(t, err)
	require.Equal(t, "false\n", out)

	code = []Instruction{insBool(false), ins(OpNot, 0), ins(OpCallPrintln, 0)}
	out, err = run(t, code, "")
	require.NoError(t, err)
	require.Equal(t, "true\n", out)
}

func TestNotOnInt(t *testing.T) {
	code := []Instruction{insInt(1), ins(OpNot, 0)}
	_, err := run(t, code, "")
	require.ErrorContains(t, err, "unsupported operator")
}

func TestComparisonInt(t *testing.T) {
	cases := []struct {
		name string
		op   OpCode
		a, b int64
		want bool
	}{
		{"eq true", OpEq, 3, 3, true},
		{"eq false", OpEq, 3, 4, false},
		{"neq true", OpNeq, 3, 4, true},
		{"neq false", OpNeq, 3, 3, false},
		{"lt true", OpLt, 3, 4, true},
		{"lt false", OpLt, 4, 3, false},
		{"lte eq", OpLte, 3, 3, true},
		{"lte lt", OpLte, 3, 4, true},
		{"lte false", OpLte, 4, 3, false},
		{"gt true", OpGt, 4, 3, true},
		{"gt false", OpGt, 3, 4, false},
		{"gte eq", OpGte, 3, 3, true},
		{"gte gt", OpGte, 4, 3, true},
		{"gte false", OpGte, 3, 4, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			code := []Instruction{insInt(c.a), insInt(c.b), ins(c.op, 0), ins(OpCallPrintln, 0)}
			out, err := run(t, code, "")
			require.NoError(t, err)
			want := "false\n"
			if c.want {
				want = "true\n"
			}
			require.Equal(t, want, out)
		})
	}
}

func TestComparisonFloat(t *testing.T) {
	code := []Instruction{insFloat(1.5), insFloat(2.5), ins(OpLt, 0), ins(OpCallPrintln, 0)}
	out, err := run(t, code, "")
	require.NoError(t, err)
	require.Equal(t, "true\n", out)
}

func TestJump(t *testing.T) {
	code := []Instruction{
		insInt(1),
		ins(OpJump, 4),
		insInt(99),
		ins(OpCallPrintln, 0),
		ins(OpCallPrintln, 0),
		ins(OpHalt, 0),
	}
	out, err := run(t, code, "")
	require.NoError(t, err)
	require.Equal(t, "1\n", out)
}

func TestJumpIfFalse(t *testing.T) {
	code := []Instruction{
		insBool(false),
		ins(OpJumpIfFalse, 4),
		insInt(99),
		ins(OpCallPrintln, 0),
		insInt(42),
		ins(OpCallPrintln, 0),
		ins(OpHalt, 0),
	}
	out, err := run(t, code, "")
	require.NoError(t, err)
	require.Equal(t, "42\n", out)
}

func TestJumpIfFalseNotTaken(t *testing.T) {
	code := []Instruction{
		insBool(true),
		ins(OpJumpIfFalse, 5),
		insInt(42),
		ins(OpCallPrintln, 0),
		ins(OpJump, 7),
		insInt(99),
		ins(OpCallPrintln, 0),
		ins(OpHalt, 0),
	}
	out, err := run(t, code, "")
	require.NoError(t, err)
	require.Equal(t, "42\n", out)
}

func TestJumpIfTrue(t *testing.T) {
	code := []Instruction{
		insBool(true),
		ins(OpJumpIfTrue, 4),
		insInt(99),
		ins(OpCallPrintln, 0),
		insInt(42),
		ins(OpCallPrintln, 0),
		ins(OpHalt, 0),
	}
	out, err := run(t, code, "")
	require.NoError(t, err)
	require.Equal(t, "42\n", out)
}

func TestToFloat(t *testing.T) {
	code := []Instruction{insInt(7), ins(OpCallToFloat, 0), ins(OpCallPrintln, 0)}
	out, err := run(t, code, "")
	require.NoError(t, err)
	require.Equal(t, "7.0\n", out)
}

func TestToInt(t *testing.T) {
	cases := []struct {
		in   float64
		want string
	}{
		{3.7, "3\n"},
		{-3.7, "-3\n"},
		{0.0, "0\n"},
		{2.0, "2\n"},
	}
	for _, c := range cases {
		code := []Instruction{insFloat(c.in), ins(OpCallToInt, 0), ins(OpCallPrintln, 0)}
		out, err := run(t, code, "")
		require.NoError(t, err)
		require.Equal(t, c.want, out)
	}
}

func TestToIntOverflow(t *testing.T) {
	code := []Instruction{insFloat(1e20), ins(OpCallToInt, 0)}
	_, err := run(t, code, "")
	require.ErrorContains(t, err, "integer overflow in toInt")
}

func TestPrintln(t *testing.T) {
	code := []Instruction{
		insInt(1), ins(OpCallPrintln, 0),
		insInt(2), ins(OpCallPrintln, 0),
	}
	out, err := run(t, code, "")
	require.NoError(t, err)
	require.Equal(t, "1\n2\n", out)
}

func TestPrintlnLeavesNoValue(t *testing.T) {
	code := []Instruction{insInt(1), ins(OpCallPrintln, 0), ins(OpPop, 0)}
	_, err := run(t, code, "")
	require.ErrorContains(t, err, "stack underflow")
}

func TestReadInt(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
		err   bool
	}{
		{"plain", "42\n", "42\n", false},
		{"negative", "-7\n", "-7\n", false},
		{"spaces", "  123  \n", "123\n", false},
		{"empty line", "\n", "", true},
		{"garbage", "abc\n", "", true},
		{"eof", "", "", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			code := []Instruction{ins(OpCallReadInt, 0), ins(OpCallPrintln, 0)}
			out, err := run(t, code, c.input)
			if c.err {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.Equal(t, c.want, out)
		})
	}
}

func TestReadFloat(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
		err   bool
	}{
		{"plain", "3.14\n", "3.14\n", false},
		{"int form", "42\n", "42.0\n", false},
		{"negative", "-0.5\n", "-0.5\n", false},
		{"exponent", "1e3\n", "1000.0\n", false},
		{"empty", "\n", "", true},
		{"garbage", "abc\n", "", true},
		{"inf", "Inf\n", "", true},
		{"nan", "NaN\n", "", true},
		{"signed exponent", "+2.5E-2\n", "0.025\n", false},
		{"underscores", "1_000.5\n", "1000.5\n", false},
		{"hex float", "0x1p2\n", "4.0\n", false},
		{"overflow", "1e309\n", "", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			code := []Instruction{ins(OpCallReadFloat, 0), ins(OpCallPrintln, 0)}
			out, err := run(t, code, c.input)
			if c.err {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.Equal(t, c.want, out)
		})
	}
}

func TestToFloatStringFormatsVM(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
		err  bool
	}{
		{"signed exponent", "+2.5E-2", "0.025\n", false},
		{"underscores", "1_000.5", "1000.5\n", false},
		{"hex float", "0x1p2", "4.0\n", false},
		{"overflow", "1e309", "", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			prog := &Program{
				Code: []Instruction{
					ins(OpPushString, 0),
					ins(OpCallToFloat, 0),
					ins(OpCallPrintln, 0),
				},
				Strings: []string{c.in},
			}
			out, err := runProg(t, prog, "")
			if c.err {
				require.ErrorContains(t, err, "toFloat")
				return
			}
			require.NoError(t, err)
			require.Equal(t, c.want, out)
		})
	}
}

func TestReadLine(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
		err   bool
	}{
		{"lf", "hello\n", "hello\n", false},
		{"crlf", "hello\r\n", "hello\n", false},
		{"eof without newline", "hello", "hello\n", false},
		{"trailing cr before eof", "hello\r", "hello\n", false},
		{"preserves spaces and tabs", "  \thello\t  \n", "  \thello\t  \n", false},
		{"empty line", "\n", "\n", false},
		{"eof empty", "", "", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			code := []Instruction{ins(OpCallReadLine, 0), ins(OpCallPrintln, 0)}
			out, err := run(t, code, c.input)
			if c.err {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.Equal(t, c.want, out)
		})
	}
}

func TestAbs(t *testing.T) {
	cases := []struct {
		name string
		in   int64
		want string
	}{
		{"zero", 0, "0\n"},
		{"positive", 5, "5\n"},
		{"negative", -5, "5\n"},
		{"one", 1, "1\n"},
		{"minus one", -1, "1\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			code := []Instruction{insInt(c.in), ins(OpCallAbs, 0), ins(OpCallPrintln, 0)}
			out, err := run(t, code, "")
			require.NoError(t, err)
			require.Equal(t, c.want, out)
		})
	}
}

func TestAbsOverflow(t *testing.T) {
	code := []Instruction{insInt(-9223372036854775808), ins(OpCallAbs, 0)}
	_, err := run(t, code, "")
	require.ErrorContains(t, err, "integer overflow in abs")
}

func TestMinMax(t *testing.T) {
	cases := []struct {
		name string
		op   OpCode
		a, b int64
		want string
	}{
		{"min a<b", OpCallMin, 1, 2, "1\n"},
		{"min a>b", OpCallMin, 5, 3, "3\n"},
		{"min eq", OpCallMin, 4, 4, "4\n"},
		{"max a<b", OpCallMax, 1, 2, "2\n"},
		{"max a>b", OpCallMax, 5, 3, "5\n"},
		{"max eq", OpCallMax, 4, 4, "4\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			code := []Instruction{
				insInt(c.a),
				insInt(c.b),
				ins(c.op, 2),
				ins(OpCallPrintln, 0),
			}
			out, err := run(t, code, "")
			require.NoError(t, err)
			require.Equal(t, c.want, out)
		})
	}
}

func TestMinMaxVariadic(t *testing.T) {
	code := []Instruction{
		insInt(3), insInt(1), insInt(4), insInt(1), insInt(5),
		ins(OpCallMin, 5),
		ins(OpCallPrintln, 0),
	}
	out, err := run(t, code, "")
	require.NoError(t, err)
	require.Equal(t, "1\n", out)
}

func TestMinZeroArgsError(t *testing.T) {
	code := []Instruction{ins(OpCallMin, 0)}
	_, err := run(t, code, "")
	require.Error(t, err)
}

func TestGlobals(t *testing.T) {
	prog := &Program{
		Code: []Instruction{
			insInt(5),
			ins(OpStoreGlobal, 0),
			ins(OpLoadGlobal, 0),
			ins(OpCallPrintln, 0),
		},
		NumGlobals: 1,
	}
	out, err := runProg(t, prog, "")
	require.NoError(t, err)
	require.Equal(t, "5\n", out)
}

func TestStoreGlobalInvalidSlot(t *testing.T) {
	prog := &Program{
		Code:       []Instruction{insInt(1), ins(OpStoreGlobal, 5)},
		NumGlobals: 1,
	}
	_, err := runProg(t, prog, "")
	require.ErrorContains(t, err, "invalid global slot")
}

func TestLoadGlobalInvalidSlot(t *testing.T) {
	prog := &Program{
		Code:       []Instruction{ins(OpLoadGlobal, 5)},
		NumGlobals: 1,
	}
	_, err := runProg(t, prog, "")
	require.ErrorContains(t, err, "invalid global slot")
}

func TestCallReturnVal(t *testing.T) {
	prog := &Program{
		Code: []Instruction{
			ins(OpCall, 0),
			ins(OpCallPrintln, 0),
			ins(OpHalt, 0),
			insInt(42),
			ins(OpReturnVal, 0),
		},
		Functions: []FuncInfo{
			{Name: "f", Addr: 3, Arity: 0, NumLocals: 0},
		},
	}
	out, err := runProg(t, prog, "")
	require.NoError(t, err)
	require.Equal(t, "42\n", out)
}

func TestCallVoid(t *testing.T) {
	prog := &Program{
		Code: []Instruction{
			ins(OpCall, 0),
			ins(OpHalt, 0),
			insInt(7),
			ins(OpCallPrintln, 0),
			ins(OpReturn, 0),
		},
		Functions: []FuncInfo{
			{Name: "f", Addr: 2, Arity: 0, NumLocals: 0},
		},
	}
	out, err := runProg(t, prog, "")
	require.NoError(t, err)
	require.Equal(t, "7\n", out)
}

func TestCallWithParams(t *testing.T) {
	prog := &Program{
		Code: []Instruction{
			insInt(2),
			insInt(3),
			ins(OpCall, 0),
			ins(OpCallPrintln, 0),
			ins(OpHalt, 0),
			ins(OpLoadLocal, 0),
			ins(OpLoadLocal, 1),
			ins(OpAdd, 0),
			ins(OpReturnVal, 0),
		},
		Functions: []FuncInfo{
			{Name: "f", Addr: 5, Arity: 2, NumLocals: 2},
		},
	}
	out, err := runProg(t, prog, "")
	require.NoError(t, err)
	require.Equal(t, "5\n", out)
}

func TestCallInvalidIndex(t *testing.T) {
	prog := &Program{
		Code:      []Instruction{ins(OpCall, 5)},
		Functions: []FuncInfo{},
	}
	_, err := runProg(t, prog, "")
	require.ErrorContains(t, err, "invalid function index")
}

func TestReturnOutsideFunction(t *testing.T) {
	_, err := run(t, []Instruction{ins(OpReturn, 0)}, "")
	require.ErrorContains(t, err, "return outside function")
}

func TestReturnValOutsideFunction(t *testing.T) {
	_, err := run(t, []Instruction{insInt(1), ins(OpReturnVal, 0)}, "")
	require.ErrorContains(t, err, "return outside function")
}

func TestLoadLocalOutsideFunction(t *testing.T) {
	_, err := run(t, []Instruction{ins(OpLoadLocal, 0)}, "")
	require.ErrorContains(t, err, "local access outside function")
}

func TestStoreLocalOutsideFunction(t *testing.T) {
	_, err := run(t, []Instruction{insInt(1), ins(OpStoreLocal, 0)}, "")
	require.ErrorContains(t, err, "local store outside function")
}

func TestHalt(t *testing.T) {
	code := []Instruction{
		insInt(42),
		ins(OpCallPrintln, 0),
		ins(OpHalt, 0),
		insInt(99),
		ins(OpCallPrintln, 0),
	}
	out, err := run(t, code, "")
	require.NoError(t, err)
	require.Equal(t, "42\n", out)
}

func TestUnknownOpcode(t *testing.T) {
	_, err := run(t, []Instruction{{Op: OpCode(255), Pos: p()}}, "")
	require.ErrorContains(t, err, "unknown opcode")
}

func TestStringsVM(t *testing.T) {
	prog := &Program{
		Code: []Instruction{
			ins(OpPushString, 0),
			ins(OpPushString, 1),
			ins(OpAdd, 0),
			ins(OpDup, 0),
			ins(OpCallPrintln, 0),
			ins(OpDup, 0),
			ins(OpCallLen, 0),
			ins(OpCallPrintln, 0),
			insInt(0),
			insInt(6),
			ins(OpCallSubstr, 0),
			ins(OpCallPrintln, 0),
			ins(OpHalt, 0),
		},
		Strings: []string{"привет", " мир"},
	}
	out, err := runProg(t, prog, "")
	require.NoError(t, err)
	require.Equal(t, "привет мир\n10\nпривет\n", out)
}

func TestStringConversionsVM(t *testing.T) {
	prog := &Program{
		Code: []Instruction{
			ins(OpPushString, 0),
			ins(OpCallToInt, 0),
			ins(OpCallToString, 0),
			ins(OpCallPrintln, 0),
			ins(OpPushString, 1),
			ins(OpCallToFloat, 0),
			ins(OpCallToString, 0),
			ins(OpCallPrintln, 0),
			ins(OpHalt, 0),
		},
		Strings: []string{" -42 ", "3.5"},
	}
	out, err := runProg(t, prog, "")
	require.NoError(t, err)
	require.Equal(t, "-42\n3.5\n", out)
}

func TestSubstrOutOfBoundsVM(t *testing.T) {
	prog := &Program{
		Code: []Instruction{
			ins(OpPushString, 0),
			insInt(1),
			insInt(5),
			ins(OpCallSubstr, 0),
		},
		Strings: []string{"abc"},
	}
	_, err := runProg(t, prog, "")
	require.ErrorContains(t, err, "out of range")
}

func TestArraysVM(t *testing.T) {
	prog := &Program{
		Code: []Instruction{
			insInt(3),
			ins(OpMakeArray, int64(KindInt)),
			ins(OpDup, 0),
			insInt(1),
			insInt(99),
			ins(OpIndexSet, 0),
			ins(OpDup, 0),
			ins(OpCallPrintln, 0),
			insInt(7),
			ins(OpCallAppend, 0),
			ins(OpDup, 0),
			ins(OpCallLen, 0),
			ins(OpCallPrintln, 0),
			insInt(3),
			ins(OpIndexGet, 0),
			ins(OpCallPrintln, 0),
			ins(OpHalt, 0),
		},
	}
	out, err := runProg(t, prog, "")
	require.NoError(t, err)
	require.Equal(t, "[0 99 0]\n4\n7\n", out)
}

func TestArrayErrorsVM(t *testing.T) {
	t.Run("index out of bounds", func(t *testing.T) {
		prog := &Program{
			Code: []Instruction{
				insInt(2),
				ins(OpMakeArray, int64(KindInt)),
				insInt(2),
				ins(OpIndexGet, 0),
			},
		}
		_, err := runProg(t, prog, "")
		require.ErrorContains(t, err, "out of bounds")
	})

	t.Run("negative length", func(t *testing.T) {
		prog := &Program{
			Code: []Instruction{
				insInt(-1),
				ins(OpMakeArray, int64(KindInt)),
			},
		}
		_, err := runProg(t, prog, "")
		require.ErrorContains(t, err, "negative array length")
	})
}

func TestMinInt64DivAndMod(t *testing.T) {
	t.Run("div overflow", func(t *testing.T) {
		code := []Instruction{insInt(math.MinInt64), insInt(-1), ins(OpDiv, 0)}
		_, err := run(t, code, "")
		require.ErrorContains(t, err, "integer overflow in division")
	})

	t.Run("mod returns zero", func(t *testing.T) {
		code := []Instruction{insInt(math.MinInt64), insInt(-1), ins(OpMod, 0), ins(OpCallPrintln, 0)}
		out, err := run(t, code, "")
		require.NoError(t, err)
		require.Equal(t, "0\n", out)
	})
}

func TestArrayIndexSetOutOfBoundsVM(t *testing.T) {
	prog := &Program{
		Code: []Instruction{
			insInt(2),
			ins(OpMakeArray, int64(KindInt)),
			insInt(2),
			insInt(42),
			ins(OpIndexSet, 0),
		},
	}
	_, err := runProg(t, prog, "")
	require.ErrorContains(t, err, "out of bounds")
}

func TestToStringBoolAndConversionErrorsVM(t *testing.T) {
	t.Run("toString bool", func(t *testing.T) {
		code := []Instruction{
			insBool(true), ins(OpCallToString, 0), ins(OpCallPrintln, 0),
			insBool(false), ins(OpCallToString, 0), ins(OpCallPrintln, 0),
		}
		out, err := run(t, code, "")
		require.NoError(t, err)
		require.Equal(t, "true\nfalse\n", out)
	})

	t.Run("toInt invalid string", func(t *testing.T) {
		prog := &Program{
			Code:    []Instruction{ins(OpPushString, 0), ins(OpCallToInt, 0)},
			Strings: []string{"abc"},
		}
		_, err := runProg(t, prog, "")
		require.ErrorContains(t, err, "toInt")
	})

	t.Run("toFloat invalid string", func(t *testing.T) {
		prog := &Program{
			Code:    []Instruction{ins(OpPushString, 0), ins(OpCallToFloat, 0)},
			Strings: []string{"NaN"},
		}
		_, err := runProg(t, prog, "")
		require.ErrorContains(t, err, "toFloat")
	})
}

func TestStoreAndLoadLocal(t *testing.T) {
	prog := &Program{
		Code: []Instruction{
			ins(OpCall, 0),
			ins(OpCallPrintln, 0),
			ins(OpHalt, 0),
			insInt(10),
			ins(OpStoreLocal, 0),
			ins(OpLoadLocal, 0),
			insInt(5),
			ins(OpAdd, 0),
			ins(OpStoreLocal, 0),
			ins(OpLoadLocal, 0),
			ins(OpReturnVal, 0),
		},
		Functions: []FuncInfo{
			{Name: "f", Addr: 3, Arity: 0, NumLocals: 1},
		},
	}
	out, err := runProg(t, prog, "")
	require.NoError(t, err)
	require.Equal(t, "15\n", out)
}
