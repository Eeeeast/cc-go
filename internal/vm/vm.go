package vm

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
	"unicode/utf8"

	"compiler/internal/lex"
)

const maxCallDepth = 10000

type RuntimeError struct {
	Pos lex.SrcPos
	Msg string
	Err error
}

func (e *RuntimeError) Error() string {
	return e.Pos.FormatError(e.Msg)
}

func (e *RuntimeError) Unwrap() error {
	return e.Err
}

func newRuntimeError(pos lex.SrcPos, format string, args ...any) error {
	return &RuntimeError{Pos: pos, Msg: fmt.Sprintf(format, args...)}
}

func wrapRuntimeError(pos lex.SrcPos, cause error, format string, args ...any) error {
	return &RuntimeError{Pos: pos, Msg: fmt.Sprintf(format, args...), Err: cause}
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
	OpPushString:    (*VM).opPushString,
	OpPushDefault:   (*VM).opPushDefault,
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
	OpMakeArray:     (*VM).opMakeArray,
	OpNewArray:      (*VM).opNewArray,
	OpIndexGet:      (*VM).opIndexGet,
	OpIndexSet:      (*VM).opIndexSet,
	OpCall:          (*VM).opCall,
	OpReturn:        (*VM).opReturn,
	OpReturnVal:     (*VM).opReturnVal,
	OpHalt:          func(*VM, *Program, Instruction) (bool, error) { return true, nil },
	OpCallPrintln:   (*VM).opCallPrintln,
	OpCallReadInt:   (*VM).opCallReadInt,
	OpCallReadFloat: (*VM).opCallReadFloat,
	OpCallReadLine:  (*VM).opCallReadLine,
	OpCallAbs:       makeUnaryOp(func(o *TypeOps, a Value, p lex.SrcPos) (Value, error) { return o.Abs(a, p) }),
	OpCallMin:       (*VM).opCallMin,
	OpCallMax:       (*VM).opCallMax,
	OpCallToFloat:   (*VM).opCallToFloat,
	OpCallToInt:     (*VM).opCallToInt,
	OpCallToString:  (*VM).opCallToString,
	OpCallLen:       (*VM).opCallLen,
	OpCallSubstr:    (*VM).opCallSubstr,
	OpCallAppend:    (*VM).opCallAppend,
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

func (v *VM) opPushString(prog *Program, ins Instruction) (bool, error) {
	idx := int(ins.Arg)
	if idx < 0 || idx >= len(prog.Strings) {
		return false, newRuntimeError(ins.Pos, "invalid string constant index %d", idx)
	}
	v.push(StringVal(prog.Strings[idx]))
	return false, nil
}

func (v *VM) opPushDefault(_ *Program, ins Instruction) (bool, error) {
	v.push(DefaultValue(ValueKind(ins.Arg)))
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

func (v *VM) resolveGlobalSlot(arg int64, pos lex.SrcPos) (int, error) {
	idx := int(arg)
	if idx < 0 || idx >= len(v.globals) {
		return 0, newRuntimeError(pos, "invalid global slot %d", idx)
	}
	return idx, nil
}

func (v *VM) opLoadGlobal(_ *Program, ins Instruction) (bool, error) {
	idx, err := v.resolveGlobalSlot(ins.Arg, ins.Pos)
	if err != nil {
		return false, err
	}
	v.push(v.globals[idx])
	return false, nil
}

func (v *VM) opStoreGlobal(_ *Program, ins Instruction) (bool, error) {
	val, err := v.pop(ins.Pos)
	if err != nil {
		return false, err
	}
	idx, err := v.resolveGlobalSlot(ins.Arg, ins.Pos)
	if err != nil {
		return false, err
	}
	v.globals[idx] = val
	return false, nil
}

func (v *VM) resolveLocalSlot(arg int64, pos lex.SrcPos, action string) (int, error) {
	if len(v.frames) == 0 {
		return 0, newRuntimeError(pos, "local %s outside function", action)
	}
	idx := v.frames[len(v.frames)-1].base + int(arg)
	if arg < 0 || idx >= len(v.stack) {
		return 0, newRuntimeError(pos, "invalid local slot %d", arg)
	}
	return idx, nil
}

func (v *VM) opLoadLocal(_ *Program, ins Instruction) (bool, error) {
	idx, err := v.resolveLocalSlot(ins.Arg, ins.Pos, "access")
	if err != nil {
		return false, err
	}
	v.push(v.stack[idx])
	return false, nil
}

func (v *VM) opStoreLocal(_ *Program, ins Instruction) (bool, error) {
	val, err := v.pop(ins.Pos)
	if err != nil {
		return false, err
	}
	idx, err := v.resolveLocalSlot(ins.Arg, ins.Pos, "store")
	if err != nil {
		return false, err
	}
	v.stack[idx] = val
	return false, nil
}

func allocValues(n int, pos lex.SrcPos) (elems []Value, err error) {
	defer func() {
		if r := recover(); r != nil {
			elems = nil
			err = newRuntimeError(pos, "cannot allocate array of length %d: %v", n, r)
		}
	}()
	return make([]Value, n), nil
}

func (v *VM) opMakeArray(_ *Program, ins Instruction) (bool, error) {
	lenVal, err := v.pop(ins.Pos)
	if err != nil {
		return false, err
	}
	if lenVal.Int < 0 {
		return false, newRuntimeError(ins.Pos, "negative array length %d", lenVal.Int)
	}
	if lenVal.Int > int64(math.MaxInt) {
		return false, newRuntimeError(ins.Pos, "array length %d out of range", lenVal.Int)
	}
	elems, err := allocValues(int(lenVal.Int), ins.Pos)
	if err != nil {
		return false, err
	}
	elemKind := ValueKind(ins.Arg)
	for i := range elems {
		elems[i] = DefaultValue(elemKind)
	}
	v.push(ArrayVal(elems))
	return false, nil
}

func (v *VM) opNewArray(_ *Program, ins Instruction) (bool, error) {
	n := int(ins.Arg)
	if n < 0 || len(v.stack) < n {
		return false, newRuntimeError(ins.Pos, "stack underflow")
	}
	elems := make([]Value, n)
	for i := n - 1; i >= 0; i-- {
		val, err := v.pop(ins.Pos)
		if err != nil {
			return false, err
		}
		elems[i] = val
	}
	v.push(ArrayVal(elems))
	return false, nil
}

func resolveArrayIndex(arrVal, idxVal Value, pos lex.SrcPos) ([]Value, int, error) {
	if arrVal.Kind != KindArray || arrVal.Arr == nil {
		return nil, 0, newRuntimeError(pos, "cannot index non-array value")
	}
	arr := *arrVal.Arr
	i := idxVal.Int
	if i < 0 || i >= int64(len(arr)) {
		return nil, 0, newRuntimeError(pos, "array index %d out of bounds [0:%d]", i, len(arr))
	}
	return arr, int(i), nil
}

func (v *VM) opIndexGet(_ *Program, ins Instruction) (bool, error) {
	idxVal, arrVal, err := v.popTwo(ins.Pos)
	if err != nil {
		return false, err
	}
	arr, i, err := resolveArrayIndex(arrVal, idxVal, ins.Pos)
	if err != nil {
		return false, err
	}
	v.push(arr[i])
	return false, nil
}

func (v *VM) opIndexSet(_ *Program, ins Instruction) (bool, error) {
	val, err := v.pop(ins.Pos)
	if err != nil {
		return false, err
	}
	idxVal, arrVal, err := v.popTwo(ins.Pos)
	if err != nil {
		return false, err
	}
	arr, i, err := resolveArrayIndex(arrVal, idxVal, ins.Pos)
	if err != nil {
		return false, err
	}
	arr[i] = val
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

func (v *VM) popFrame(pos lex.SrcPos) error {
	if len(v.frames) == 0 {
		return newRuntimeError(pos, "return outside function")
	}
	frame := v.frames[len(v.frames)-1]
	v.frames = v.frames[:len(v.frames)-1]
	v.stack = v.stack[:frame.base]
	v.ip = frame.retIP
	return nil
}

func (v *VM) opReturn(_ *Program, ins Instruction) (bool, error) {
	return false, v.popFrame(ins.Pos)
}

func (v *VM) opReturnVal(_ *Program, ins Instruction) (bool, error) {
	retVal, err := v.pop(ins.Pos)
	if err != nil {
		return false, err
	}
	if err := v.popFrame(ins.Pos); err != nil {
		return false, err
	}
	v.push(retVal)
	return false, nil
}

func (v *VM) opCallPrintln(_ *Program, ins Instruction) (bool, error) {
	x, err := v.pop(ins.Pos)
	if err != nil {
		return false, err
	}
	_, err = fmt.Fprintln(v.out, x.Ops().Format(x))
	if err != nil {
		return false, wrapRuntimeError(ins.Pos, err, "output error: %v", err)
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

func (v *VM) opCallReadLine(_ *Program, ins Instruction) (bool, error) {
	line, err := v.readRawLine(ins.Pos)
	if err != nil {
		return false, err
	}
	v.push(StringVal(line))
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
	if x.Kind == KindString {
		f, err := parseFiniteFloat(x.Str, ins.Pos, "toFloat")
		if err != nil {
			return false, err
		}
		v.push(FloatVal(f))
		return false, nil
	}
	v.push(FloatVal(float64(x.Int)))
	return false, nil
}

func (v *VM) opCallToInt(_ *Program, ins Instruction) (bool, error) {
	x, err := v.pop(ins.Pos)
	if err != nil {
		return false, err
	}
	if x.Kind == KindString {
		n, err := parseInt64String(x.Str, ins.Pos, "toInt")
		if err != nil {
			return false, err
		}
		v.push(IntVal(n))
		return false, nil
	}
	if math.IsNaN(x.Float) || math.IsInf(x.Float, 0) || x.Float < minInt64Float || x.Float >= maxInt64BoundFloat {
		return false, newRuntimeError(ins.Pos, "integer overflow in toInt")
	}
	v.push(IntVal(int64(x.Float)))
	return false, nil
}

func (v *VM) opCallToString(_ *Program, ins Instruction) (bool, error) {
	x, err := v.pop(ins.Pos)
	if err != nil {
		return false, err
	}
	v.push(StringVal(x.Ops().Format(x)))
	return false, nil
}

func (v *VM) opCallLen(_ *Program, ins Instruction) (bool, error) {
	x, err := v.pop(ins.Pos)
	if err != nil {
		return false, err
	}
	switch x.Kind {
	case KindString:
		v.push(IntVal(int64(utf8.RuneCountInString(x.Str))))
		return false, nil
	case KindArray:
		if x.Arr == nil {
			v.push(IntVal(0))
			return false, nil
		}
		v.push(IntVal(int64(len(*x.Arr))))
		return false, nil
	default:
		return false, newRuntimeError(ins.Pos, "unsupported argument for len")
	}
}

func (v *VM) opCallSubstr(_ *Program, ins Instruction) (bool, error) {
	lenVal, err := v.pop(ins.Pos)
	if err != nil {
		return false, err
	}
	startVal, strVal, err := v.popTwo(ins.Pos)
	if err != nil {
		return false, err
	}
	runes := []rune(strVal.Str)
	start, length := startVal.Int, lenVal.Int
	if start < 0 || length < 0 || start > int64(len(runes)) || length > int64(len(runes))-start {
		return false, newRuntimeError(ins.Pos, "substr bounds [%d:%d+%d] out of range for string of length %d", start, start, length, len(runes))
	}
	v.push(StringVal(string(runes[start : start+length])))
	return false, nil
}

func (v *VM) opCallAppend(_ *Program, ins Instruction) (bool, error) {
	elem, arrVal, err := v.popTwo(ins.Pos)
	if err != nil {
		return false, err
	}
	if arrVal.Kind != KindArray || arrVal.Arr == nil {
		return false, newRuntimeError(ins.Pos, "append requires array value")
	}
	src := *arrVal.Arr
	dst := make([]Value, len(src)+1)
	copy(dst, src)
	dst[len(src)] = elem
	v.push(ArrayVal(dst))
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

func (v *VM) readRawLine(pos lex.SrcPos) (string, error) {
	line, err := v.in.ReadString('\n')
	if err != nil && (!errors.Is(err, io.EOF) || len(line) == 0) {
		return "", wrapRuntimeError(pos, err, "input error: %v", err)
	}
	line = strings.TrimPrefix(line, "\ufeff")
	line = strings.TrimSuffix(line, "\n")
	line = strings.TrimSuffix(line, "\r")
	return line, nil
}

func (v *VM) readLine(pos lex.SrcPos) (string, error) {
	line, err := v.readRawLine(pos)
	if err != nil {
		return "", err
	}
	return strings.Trim(line, " \t\r\n"), nil
}

func parseInt64String(s string, pos lex.SrcPos, ctx string) (int64, error) {
	trimmed := strings.Trim(s, " \t\r\n")
	if trimmed == "" {
		return 0, newRuntimeError(pos, "%s: expected integer, got empty string", ctx)
	}
	n, err := strconv.ParseInt(trimmed, 10, 64)
	if err != nil {
		return 0, wrapRuntimeError(pos, err, "%s: invalid 64-bit integer %q", ctx, trimmed)
	}
	return n, nil
}

func parseFiniteFloat(s string, pos lex.SrcPos, ctx string) (float64, error) {
	trimmed := strings.Trim(s, " \t\r\n")
	if trimmed == "" {
		return 0, newRuntimeError(pos, "%s: expected float, got empty string", ctx)
	}
	f, err := strconv.ParseFloat(trimmed, 64)
	if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
		return 0, wrapRuntimeError(pos, err, "%s: invalid finite float64 %q", ctx, trimmed)
	}
	return f, nil
}

func (v *VM) readNonEmptyLine(pos lex.SrcPos, expected string) (string, error) {
	trimmed, err := v.readLine(pos)
	if err != nil {
		return "", err
	}
	if trimmed == "" {
		return "", newRuntimeError(pos, "input error: expected %s, got empty line", expected)
	}
	return trimmed, nil
}

func (v *VM) readInt(pos lex.SrcPos) (int64, error) {
	trimmed, err := v.readNonEmptyLine(pos, "integer")
	if err != nil {
		return 0, err
	}
	return parseInt64String(trimmed, pos, "input error")
}

func (v *VM) readFloat(pos lex.SrcPos) (float64, error) {
	trimmed, err := v.readNonEmptyLine(pos, "float")
	if err != nil {
		return 0, err
	}
	return parseFiniteFloat(trimmed, pos, "input error")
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
