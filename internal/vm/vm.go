package vm

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"

	"compiler/internal/lex"
)

const maxCallDepth = 10000

type RuntimeError struct {
	Pos lex.SrcPos
	Msg string
}

func (e *RuntimeError) Error() string {
	return e.Pos.FormatError(e.Msg)
}

func newRuntimeError(pos lex.SrcPos, format string, args ...any) error {
	return &RuntimeError{Pos: pos, Msg: fmt.Sprintf(format, args...)}
}

type callFrame struct {
	retIP int
	base  int
}

type VM struct {
	in      *bufio.Reader
	out     io.Writer
	globals []Value
	stack   []Value
	frames  []callFrame
	ip      int
}

func New(in io.Reader, out io.Writer) *VM {
	return &VM{
		in:  bufio.NewReader(in),
		out: out,
	}
}

func (v *VM) Run(prog *Program) error {
	v.globals = make([]Value, prog.NumGlobals)
	v.stack = v.stack[:0]
	v.frames = v.frames[:0]
	v.ip = 0

	code := prog.Code
	for v.ip < len(code) {
		ins := code[v.ip]
		v.ip++

		switch ins.Op {
		case OpPushInt:
			v.push(IntVal(ins.Arg))

		case OpPushFloat:
			v.push(FloatVal(math.Float64frombits(uint64(ins.Arg))))

		case OpPushBool:
			v.push(BoolVal(ins.Arg != 0))

		case OpDup:
			if len(v.stack) == 0 {
				return newRuntimeError(ins.Pos, "stack underflow")
			}
			v.push(v.stack[len(v.stack)-1])

		case OpPop:
			if _, err := v.pop(ins.Pos); err != nil {
				return err
			}

		case OpAdd:
			if err := v.execBinary(ins.Pos, func(ops *TypeOps, a, b Value, pos lex.SrcPos) (Value, error) {
				return ops.Add(a, b, pos)
			}); err != nil {
				return err
			}

		case OpSub:
			if err := v.execBinary(ins.Pos, func(ops *TypeOps, a, b Value, pos lex.SrcPos) (Value, error) {
				return ops.Sub(a, b, pos)
			}); err != nil {
				return err
			}

		case OpMul:
			if err := v.execBinary(ins.Pos, func(ops *TypeOps, a, b Value, pos lex.SrcPos) (Value, error) {
				return ops.Mul(a, b, pos)
			}); err != nil {
				return err
			}

		case OpDiv:
			if err := v.execBinary(ins.Pos, func(ops *TypeOps, a, b Value, pos lex.SrcPos) (Value, error) {
				return ops.Div(a, b, pos)
			}); err != nil {
				return err
			}

		case OpMod:
			if err := v.execBinary(ins.Pos, func(ops *TypeOps, a, b Value, pos lex.SrcPos) (Value, error) {
				return ops.Mod(a, b, pos)
			}); err != nil {
				return err
			}

		case OpNeg:
			a, err := v.pop(ins.Pos)
			if err != nil {
				return err
			}
			res, err := a.Ops().Neg(a, ins.Pos)
			if err != nil {
				return err
			}
			v.push(res)

		case OpNot:
			a, err := v.pop(ins.Pos)
			if err != nil {
				return err
			}
			res, err := a.Ops().Not(a, ins.Pos)
			if err != nil {
				return err
			}
			v.push(res)

		case OpEq:
			if err := v.execBinary(ins.Pos, func(ops *TypeOps, a, b Value, pos lex.SrcPos) (Value, error) {
				return ops.Eq(a, b, pos)
			}); err != nil {
				return err
			}

		case OpNeq:
			if err := v.execBinary(ins.Pos, func(ops *TypeOps, a, b Value, pos lex.SrcPos) (Value, error) {
				return ops.Neq(a, b, pos)
			}); err != nil {
				return err
			}

		case OpLt:
			if err := v.execBinary(ins.Pos, func(ops *TypeOps, a, b Value, pos lex.SrcPos) (Value, error) {
				return ops.Lt(a, b, pos)
			}); err != nil {
				return err
			}

		case OpLte:
			if err := v.execBinary(ins.Pos, func(ops *TypeOps, a, b Value, pos lex.SrcPos) (Value, error) {
				return ops.Lte(a, b, pos)
			}); err != nil {
				return err
			}

		case OpGt:
			if err := v.execBinary(ins.Pos, func(ops *TypeOps, a, b Value, pos lex.SrcPos) (Value, error) {
				return ops.Gt(a, b, pos)
			}); err != nil {
				return err
			}

		case OpGte:
			if err := v.execBinary(ins.Pos, func(ops *TypeOps, a, b Value, pos lex.SrcPos) (Value, error) {
				return ops.Gte(a, b, pos)
			}); err != nil {
				return err
			}

		case OpJump:
			v.ip = int(ins.Arg)

		case OpJumpIfFalse:
			cond, err := v.pop(ins.Pos)
			if err != nil {
				return err
			}
			if !cond.Bool {
				v.ip = int(ins.Arg)
			}

		case OpJumpIfTrue:
			cond, err := v.pop(ins.Pos)
			if err != nil {
				return err
			}
			if cond.Bool {
				v.ip = int(ins.Arg)
			}

		case OpLoadGlobal:
			idx := int(ins.Arg)
			if idx < 0 || idx >= len(v.globals) {
				return newRuntimeError(ins.Pos, "invalid global slot %d", idx)
			}
			v.push(v.globals[idx])

		case OpStoreGlobal:
			val, err := v.pop(ins.Pos)
			if err != nil {
				return err
			}
			idx := int(ins.Arg)
			if idx < 0 || idx >= len(v.globals) {
				return newRuntimeError(ins.Pos, "invalid global slot %d", idx)
			}
			v.globals[idx] = val

		case OpLoadLocal:
			if len(v.frames) == 0 {
				return newRuntimeError(ins.Pos, "local access outside function")
			}
			idx := v.frames[len(v.frames)-1].base + int(ins.Arg)
			if ins.Arg < 0 || idx >= len(v.stack) {
				return newRuntimeError(ins.Pos, "invalid local slot %d", ins.Arg)
			}
			v.push(v.stack[idx])

		case OpStoreLocal:
			if len(v.frames) == 0 {
				return newRuntimeError(ins.Pos, "local store outside function")
			}
			val, err := v.pop(ins.Pos)
			if err != nil {
				return err
			}
			idx := v.frames[len(v.frames)-1].base + int(ins.Arg)
			if ins.Arg < 0 || idx >= len(v.stack) {
				return newRuntimeError(ins.Pos, "invalid local slot %d", ins.Arg)
			}
			v.stack[idx] = val

		case OpCall:
			funcIdx := int(ins.Arg)
			if funcIdx < 0 || funcIdx >= len(prog.Functions) {
				return newRuntimeError(ins.Pos, "invalid function index %d", funcIdx)
			}
			if len(v.frames) >= maxCallDepth {
				return newRuntimeError(ins.Pos, "stack overflow: max call depth exceeded")
			}
			fn := prog.Functions[funcIdx]
			if len(v.stack) < fn.Arity {
				return newRuntimeError(ins.Pos, "stack underflow on call to %s", fn.Name)
			}
			base := len(v.stack) - fn.Arity
			for i := fn.Arity; i < fn.NumLocals; i++ {
				v.stack = append(v.stack, Value{})
			}
			v.frames = append(v.frames, callFrame{retIP: v.ip, base: base})
			v.ip = fn.Addr

		case OpReturn:
			if len(v.frames) == 0 {
				return newRuntimeError(ins.Pos, "return outside function")
			}
			frame := v.frames[len(v.frames)-1]
			v.frames = v.frames[:len(v.frames)-1]
			v.stack = v.stack[:frame.base]
			v.ip = frame.retIP

		case OpReturnVal:
			if len(v.frames) == 0 {
				return newRuntimeError(ins.Pos, "return outside function")
			}
			retVal, err := v.pop(ins.Pos)
			if err != nil {
				return err
			}
			frame := v.frames[len(v.frames)-1]
			v.frames = v.frames[:len(v.frames)-1]
			v.stack = v.stack[:frame.base]
			v.push(retVal)
			v.ip = frame.retIP

		case OpHalt:
			return nil

		case OpCallPrintln:
			x, err := v.pop(ins.Pos)
			if err != nil {
				return err
			}
			if _, err := fmt.Fprintln(v.out, x.Ops().Format(x)); err != nil {
				return newRuntimeError(ins.Pos, "output error: %v", err)
			}

		case OpCallReadInt:
			x, err := v.readInt(ins.Pos)
			if err != nil {
				return err
			}
			v.push(IntVal(x))

		case OpCallReadFloat:
			x, err := v.readFloat(ins.Pos)
			if err != nil {
				return err
			}
			v.push(FloatVal(x))

		case OpCallAbs:
			x, err := v.pop(ins.Pos)
			if err != nil {
				return err
			}
			res, err := x.Ops().Abs(x, ins.Pos)
			if err != nil {
				return err
			}
			v.push(res)

		case OpCallMin:
			res, err := v.popVariadicFold(int(ins.Arg), ins.Pos, func(ops *TypeOps, a, b Value, pos lex.SrcPos) (Value, error) {
				return ops.Min(a, b, pos)
			})
			if err != nil {
				return err
			}
			v.push(res)

		case OpCallMax:
			res, err := v.popVariadicFold(int(ins.Arg), ins.Pos, func(ops *TypeOps, a, b Value, pos lex.SrcPos) (Value, error) {
				return ops.Max(a, b, pos)
			})
			if err != nil {
				return err
			}
			v.push(res)

		case OpCallToFloat:
			x, err := v.pop(ins.Pos)
			if err != nil {
				return err
			}
			v.push(FloatVal(float64(x.Int)))

		case OpCallToInt:
			x, err := v.pop(ins.Pos)
			if err != nil {
				return err
			}
			// -2^63 представимо точно, +2^63 уже переполняет int64
			if math.IsNaN(x.Float) || math.IsInf(x.Float, 0) ||
				x.Float < -9223372036854775808.0 || x.Float >= 9223372036854775808.0 {
				return newRuntimeError(ins.Pos, "integer overflow in toInt")
			}
			v.push(IntVal(int64(x.Float)))

		default:
			return newRuntimeError(ins.Pos, "unknown opcode %d", ins.Op)
		}
	}

	return nil
}

func (v *VM) execBinary(pos lex.SrcPos, fn func(ops *TypeOps, a, b Value, pos lex.SrcPos) (Value, error)) error {
	b, a, err := v.popTwo(pos)
	if err != nil {
		return err
	}
	res, err := fn(a.Ops(), a, b, pos)
	if err != nil {
		return err
	}
	v.push(res)
	return nil
}

func (v *VM) push(val Value) {
	v.stack = append(v.stack, val)
}

func (v *VM) pop(pos lex.SrcPos) (Value, error) {
	if len(v.stack) == 0 {
		return Value{}, newRuntimeError(pos, "stack underflow")
	}
	n := len(v.stack) - 1
	val := v.stack[n]
	v.stack = v.stack[:n]
	return val, nil
}

func (v *VM) popTwo(pos lex.SrcPos) (b Value, a Value, err error) {
	b, err = v.pop(pos)
	if err != nil {
		return Value{}, Value{}, err
	}
	a, err = v.pop(pos)
	if err != nil {
		return Value{}, Value{}, err
	}
	return b, a, nil
}

func (v *VM) popVariadicFold(argc int, pos lex.SrcPos, fn func(ops *TypeOps, a, b Value, pos lex.SrcPos) (Value, error)) (Value, error) {
	if argc < 1 {
		return Value{}, newRuntimeError(pos, "expected at least 1 argument")
	}
	acc, err := v.pop(pos)
	if err != nil {
		return Value{}, err
	}
	for i := 1; i < argc; i++ {
		val, err := v.pop(pos)
		if err != nil {
			return Value{}, err
		}
		acc, err = fn(acc.Ops(), acc, val, pos)
		if err != nil {
			return Value{}, err
		}
	}
	return acc, nil
}

func (v *VM) readLine(pos lex.SrcPos) (string, error) {
	line, err := v.in.ReadString('\n')
	if err != nil && (!errors.Is(err, io.EOF) || len(line) == 0) {
		return "", newRuntimeError(pos, "input error: %v", err)
	}
	line = strings.TrimPrefix(line, "\ufeff")
	return strings.Trim(line, " \t\r\n"), nil
}

func (v *VM) readInt(pos lex.SrcPos) (int64, error) {
	trimmed, err := v.readLine(pos)
	if err != nil {
		return 0, err
	}
	if trimmed == "" {
		return 0, newRuntimeError(pos, "input error: expected integer, got empty line")
	}
	n, err := strconv.ParseInt(trimmed, 10, 64)
	if err != nil {
		return 0, newRuntimeError(pos, "input error: invalid 64-bit integer %q", trimmed)
	}
	return n, nil
}

func (v *VM) readFloat(pos lex.SrcPos) (float64, error) {
	trimmed, err := v.readLine(pos)
	if err != nil {
		return 0, err
	}
	if trimmed == "" {
		return 0, newRuntimeError(pos, "input error: expected float, got empty line")
	}
	f, err := strconv.ParseFloat(trimmed, 64)
	if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
		return 0, newRuntimeError(pos, "input error: invalid finite float64 %q", trimmed)
	}
	return f, nil
}

func checkedAdd(a, b int64, pos lex.SrcPos) (int64, error) {
	if (b > 0 && a > math.MaxInt64-b) || (b < 0 && a < math.MinInt64-b) {
		return 0, newRuntimeError(pos, "integer overflow in addition")
	}
	return a + b, nil
}

func checkedSub(a, b int64, pos lex.SrcPos) (int64, error) {
	if (b < 0 && a > math.MaxInt64+b) || (b > 0 && a < math.MinInt64+b) {
		return 0, newRuntimeError(pos, "integer overflow in subtraction")
	}
	return a - b, nil
}

func checkedMul(a, b int64, pos lex.SrcPos) (int64, error) {
	if a == 0 || b == 0 {
		return 0, nil
	}
	if (a == math.MinInt64 && b == -1) || (b == math.MinInt64 && a == -1) {
		return 0, newRuntimeError(pos, "integer overflow in multiplication")
	}
	res := a * b
	if res/a != b {
		return 0, newRuntimeError(pos, "integer overflow in multiplication")
	}
	return res, nil
}

func checkedDiv(a, b int64, pos lex.SrcPos) (int64, error) {
	if b == 0 {
		return 0, newRuntimeError(pos, "division by zero")
	}
	if a == math.MinInt64 && b == -1 {
		return 0, newRuntimeError(pos, "integer overflow in division")
	}
	return a / b, nil
}

func checkedMod(a, b int64, pos lex.SrcPos) (int64, error) {
	if b == 0 {
		return 0, newRuntimeError(pos, "modulo by zero")
	}
	if a == math.MinInt64 && b == -1 {
		return 0, nil
	}
	return a % b, nil
}
