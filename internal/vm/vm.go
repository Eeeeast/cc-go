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

const (
	minInt64Float      = -9223372036854775808.0
	maxInt64BoundFloat = 9223372036854775808.0
)

type opHandler func(v *VM, prog *Program, ins Instruction) (halt bool, err error)

var opTable = [...]opHandler{
	OpPushInt:       (*VM).opPushInt,
	OpPushFloat:     (*VM).opPushFloat,
	OpPushBool:      (*VM).opPushBool,
	OpDup:           (*VM).opDup,
	OpPop:           (*VM).opPop,
	OpAdd:           makeBinOp(func(o *TypeOps, a, b Value, p lex.SrcPos) (Value, error) { return o.Add(a, b, p) }),
	OpSub:           makeBinOp(func(o *TypeOps, a, b Value, p lex.SrcPos) (Value, error) { return o.Sub(a, b, p) }),
	OpMul:           makeBinOp(func(o *TypeOps, a, b Value, p lex.SrcPos) (Value, error) { return o.Mul(a, b, p) }),
	OpDiv:           makeBinOp(func(o *TypeOps, a, b Value, p lex.SrcPos) (Value, error) { return o.Div(a, b, p) }),
	OpMod:           makeBinOp(func(o *TypeOps, a, b Value, p lex.SrcPos) (Value, error) { return o.Mod(a, b, p) }),
	OpNeg:           makeUnaryOp(func(o *TypeOps, a Value, p lex.SrcPos) (Value, error) { return o.Neg(a, p) }),
	OpNot:           makeUnaryOp(func(o *TypeOps, a Value, p lex.SrcPos) (Value, error) { return o.Not(a, p) }),
	OpEq:            makeBinOp(func(o *TypeOps, a, b Value, p lex.SrcPos) (Value, error) { return o.Eq(a, b, p) }),
	OpNeq:           makeBinOp(func(o *TypeOps, a, b Value, p lex.SrcPos) (Value, error) { return o.Neq(a, b, p) }),
	OpLt:            makeBinOp(func(o *TypeOps, a, b Value, p lex.SrcPos) (Value, error) { return o.Lt(a, b, p) }),
	OpLte:           makeBinOp(func(o *TypeOps, a, b Value, p lex.SrcPos) (Value, error) { return o.Lte(a, b, p) }),
	OpGt:            makeBinOp(func(o *TypeOps, a, b Value, p lex.SrcPos) (Value, error) { return o.Gt(a, b, p) }),
	OpGte:           makeBinOp(func(o *TypeOps, a, b Value, p lex.SrcPos) (Value, error) { return o.Gte(a, b, p) }),
	OpJump:          (*VM).opJump,
	OpJumpIfFalse:   (*VM).opJumpIfFalse,
	OpJumpIfTrue:    (*VM).opJumpIfTrue,
	OpLoadGlobal:    (*VM).opLoadGlobal,
	OpStoreGlobal:   (*VM).opStoreGlobal,
	OpLoadLocal:     (*VM).opLoadLocal,
	OpStoreLocal:    (*VM).opStoreLocal,
	OpCall:          (*VM).opCall,
	OpReturn:        (*VM).opReturn,
	OpReturnVal:     (*VM).opReturnVal,
	OpHalt:          func(*VM, *Program, Instruction) (bool, error) { return true, nil },
	OpCallPrintln:   (*VM).opCallPrintln,
	OpCallReadInt:   (*VM).opCallReadInt,
	OpCallReadFloat: (*VM).opCallReadFloat,
	OpCallAbs:       makeUnaryOp(func(o *TypeOps, a Value, p lex.SrcPos) (Value, error) { return o.Abs(a, p) }),
	OpCallMin:       (*VM).opCallMin,
	OpCallMax:       (*VM).opCallMax,
	OpCallToFloat:   (*VM).opCallToFloat,
	OpCallToInt:     (*VM).opCallToInt,
}

func makeBinOp(fn func(*TypeOps, Value, Value, lex.SrcPos) (Value, error)) opHandler {
	return func(v *VM, _ *Program, ins Instruction) (bool, error) {
		return false, v.execBinary(ins.Pos, fn)
	}
}

func makeUnaryOp(fn func(*TypeOps, Value, lex.SrcPos) (Value, error)) opHandler {
	return func(v *VM, _ *Program, ins Instruction) (bool, error) {
		a, err := v.pop(ins.Pos)
		if err != nil {
			return false, err
		}
		res, err := fn(a.Ops(), a, ins.Pos)
		if err != nil {
			return false, err
		}
		v.push(res)
		return false, nil
	}
}

func (v *VM) Run(prog *Program) error {
	v.globals = make([]Value, prog.NumGlobals)
	v.stack = v.stack[:0]
	v.frames = v.frames[:0]
	v.ip = 0

	for v.ip < len(prog.Code) {
		ins := prog.Code[v.ip]
		v.ip++

		if int(ins.Op) >= len(opTable) || opTable[ins.Op] == nil {
			return newRuntimeError(ins.Pos, "unknown opcode %d", ins.Op)
		}
		halt, err := opTable[ins.Op](v, prog, ins)
		if err != nil {
			return err
		}
		if halt {
			return nil
		}
	}
	return nil
}

func (v *VM) opPushInt(_ *Program, ins Instruction) (bool, error) {
	v.push(IntVal(ins.Arg))
	return false, nil
}

func (v *VM) opPushFloat(_ *Program, ins Instruction) (bool, error) {
	v.push(FloatVal(math.Float64frombits(uint64(ins.Arg))))
	return false, nil
}

func (v *VM) opPushBool(_ *Program, ins Instruction) (bool, error) {
	v.push(BoolVal(ins.Arg != 0))
	return false, nil
}

func (v *VM) opDup(_ *Program, ins Instruction) (bool, error) {
	if len(v.stack) == 0 {
		return false, newRuntimeError(ins.Pos, "stack underflow")
	}
	v.push(v.stack[len(v.stack)-1])
	return false, nil
}

func (v *VM) opPop(_ *Program, ins Instruction) (bool, error) {
	_, err := v.pop(ins.Pos)
	return false, err
}

func (v *VM) opJump(_ *Program, ins Instruction) (bool, error) {
	v.ip = int(ins.Arg)
	return false, nil
}

func (v *VM) opJumpIfFalse(_ *Program, ins Instruction) (bool, error) {
	cond, err := v.pop(ins.Pos)
	if err != nil {
		return false, err
	}
	if !cond.Bool {
		v.ip = int(ins.Arg)
	}
	return false, nil
}

func (v *VM) opJumpIfTrue(_ *Program, ins Instruction) (bool, error) {
	cond, err := v.pop(ins.Pos)
	if err != nil {
		return false, err
	}
	if cond.Bool {
		v.ip = int(ins.Arg)
	}
	return false, nil
}

func (v *VM) opLoadGlobal(_ *Program, ins Instruction) (bool, error) {
	idx := int(ins.Arg)
	if idx < 0 || idx >= len(v.globals) {
		return false, newRuntimeError(ins.Pos, "invalid global slot %d", idx)
	}
	v.push(v.globals[idx])
	return false, nil
}

func (v *VM) opStoreGlobal(_ *Program, ins Instruction) (bool, error) {
	val, err := v.pop(ins.Pos)
	if err != nil {
		return false, err
	}
	idx := int(ins.Arg)
	if idx < 0 || idx >= len(v.globals) {
		return false, newRuntimeError(ins.Pos, "invalid global slot %d", idx)
	}
	v.globals[idx] = val
	return false, nil
}

func (v *VM) opLoadLocal(_ *Program, ins Instruction) (bool, error) {
	if len(v.frames) == 0 {
		return false, newRuntimeError(ins.Pos, "local access outside function")
	}
	idx := v.frames[len(v.frames)-1].base + int(ins.Arg)
	if ins.Arg < 0 || idx >= len(v.stack) {
		return false, newRuntimeError(ins.Pos, "invalid local slot %d", ins.Arg)
	}
	v.push(v.stack[idx])
	return false, nil
}

func (v *VM) opStoreLocal(_ *Program, ins Instruction) (bool, error) {
	if len(v.frames) == 0 {
		return false, newRuntimeError(ins.Pos, "local store outside function")
	}
	val, err := v.pop(ins.Pos)
	if err != nil {
		return false, err
	}
	idx := v.frames[len(v.frames)-1].base + int(ins.Arg)
	if ins.Arg < 0 || idx >= len(v.stack) {
		return false, newRuntimeError(ins.Pos, "invalid local slot %d", ins.Arg)
	}
	v.stack[idx] = val
	return false, nil
}

func (v *VM) opCall(prog *Program, ins Instruction) (bool, error) {
	funcIdx := int(ins.Arg)
	if funcIdx < 0 || funcIdx >= len(prog.Functions) {
		return false, newRuntimeError(ins.Pos, "invalid function index %d", funcIdx)
	}
	if len(v.frames) >= maxCallDepth {
		return false, newRuntimeError(ins.Pos, "stack overflow: max call depth exceeded")
	}
	fn := prog.Functions[funcIdx]
	if len(v.stack) < fn.Arity {
		return false, newRuntimeError(ins.Pos, "stack underflow on call to %s", fn.Name)
	}
	base := len(v.stack) - fn.Arity
	for i := fn.Arity; i < fn.NumLocals; i++ {
		v.stack = append(v.stack, Value{})
	}
	v.frames = append(v.frames, callFrame{retIP: v.ip, base: base})
	v.ip = fn.Addr
	return false, nil
}

func (v *VM) opReturn(_ *Program, ins Instruction) (bool, error) {
	if len(v.frames) == 0 {
		return false, newRuntimeError(ins.Pos, "return outside function")
	}
	frame := v.frames[len(v.frames)-1]
	v.frames = v.frames[:len(v.frames)-1]
	v.stack = v.stack[:frame.base]
	v.ip = frame.retIP
	return false, nil
}

func (v *VM) opReturnVal(_ *Program, ins Instruction) (bool, error) {
	if len(v.frames) == 0 {
		return false, newRuntimeError(ins.Pos, "return outside function")
	}
	retVal, err := v.pop(ins.Pos)
	if err != nil {
		return false, err
	}
	frame := v.frames[len(v.frames)-1]
	v.frames = v.frames[:len(v.frames)-1]
	v.stack = v.stack[:frame.base]
	v.push(retVal)
	v.ip = frame.retIP
	return false, nil
}

func (v *VM) opCallPrintln(_ *Program, ins Instruction) (bool, error) {
	x, err := v.pop(ins.Pos)
	if err != nil {
		return false, err
	}
	if _, err := fmt.Fprintln(v.out, x.Ops().Format(x)); err != nil {
		return false, newRuntimeError(ins.Pos, "output error: %v", err)
	}
	return false, nil
}

func (v *VM) opCallReadInt(_ *Program, ins Instruction) (bool, error) {
	x, err := v.readInt(ins.Pos)
	if err != nil {
		return false, err
	}
	v.push(IntVal(x))
	return false, nil
}

func (v *VM) opCallReadFloat(_ *Program, ins Instruction) (bool, error) {
	x, err := v.readFloat(ins.Pos)
	if err != nil {
		return false, err
	}
	v.push(FloatVal(x))
	return false, nil
}

func (v *VM) opCallMin(_ *Program, ins Instruction) (bool, error) {
	res, err := v.popVariadicFold(int(ins.Arg), ins.Pos, func(ops *TypeOps, a, b Value, pos lex.SrcPos) (Value, error) {
		return ops.Min(a, b, pos)
	})
	if err != nil {
		return false, err
	}
	v.push(res)
	return false, nil
}

func (v *VM) opCallMax(_ *Program, ins Instruction) (bool, error) {
	res, err := v.popVariadicFold(int(ins.Arg), ins.Pos, func(ops *TypeOps, a, b Value, pos lex.SrcPos) (Value, error) {
		return ops.Max(a, b, pos)
	})
	if err != nil {
		return false, err
	}
	v.push(res)
	return false, nil
}

func (v *VM) opCallToFloat(_ *Program, ins Instruction) (bool, error) {
	x, err := v.pop(ins.Pos)
	if err != nil {
		return false, err
	}
	v.push(FloatVal(float64(x.Int)))
	return false, nil
}

func (v *VM) opCallToInt(_ *Program, ins Instruction) (bool, error) {
	x, err := v.pop(ins.Pos)
	if err != nil {
		return false, err
	}
	if math.IsNaN(x.Float) || math.IsInf(x.Float, 0) || x.Float < minInt64Float || x.Float >= maxInt64BoundFloat {
		return false, newRuntimeError(ins.Pos, "integer overflow in toInt")
	}
	v.push(IntVal(int64(x.Float)))
	return false, nil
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
