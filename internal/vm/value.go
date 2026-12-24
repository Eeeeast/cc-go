package vm

import (
	"math"
	"strconv"
	"strings"

	"compiler/internal/lex"
)

type ValueKind uint8

const (
	KindInt ValueKind = iota
	KindFloat
	KindBool
	KindString
	KindArray
)

type Value struct {
	Kind  ValueKind
	Int   int64
	Float float64
	Bool  bool
	Str   string
	Arr   *[]Value
}

func IntVal(v int64) Value     { return Value{Kind: KindInt, Int: v} }
func FloatVal(v float64) Value { return Value{Kind: KindFloat, Float: v} }
func BoolVal(v bool) Value     { return Value{Kind: KindBool, Bool: v} }
func StringVal(v string) Value { return Value{Kind: KindString, Str: v} }
func ArrayVal(elems []Value) Value {
	s := elems
	return Value{Kind: KindArray, Arr: &s}
}

func DefaultValue(kind ValueKind) Value {
	switch kind {
	case KindFloat:
		return FloatVal(0.0)
	case KindBool:
		return BoolVal(false)
	case KindString:
		return StringVal("")
	case KindArray:
		return ArrayVal(make([]Value, 0))
	default:
		return IntVal(0)
	}
}

type TypeOps struct {
	Add    func(a, b Value, pos lex.SrcPos) (Value, error)
	Sub    func(a, b Value, pos lex.SrcPos) (Value, error)
	Mul    func(a, b Value, pos lex.SrcPos) (Value, error)
	Div    func(a, b Value, pos lex.SrcPos) (Value, error)
	Mod    func(a, b Value, pos lex.SrcPos) (Value, error)
	Neg    func(a Value, pos lex.SrcPos) (Value, error)
	Not    func(a Value, pos lex.SrcPos) (Value, error)
	Eq     func(a, b Value, pos lex.SrcPos) (Value, error)
	Neq    func(a, b Value, pos lex.SrcPos) (Value, error)
	Lt     func(a, b Value, pos lex.SrcPos) (Value, error)
	Lte    func(a, b Value, pos lex.SrcPos) (Value, error)
	Gt     func(a, b Value, pos lex.SrcPos) (Value, error)
	Gte    func(a, b Value, pos lex.SrcPos) (Value, error)
	Abs    func(a Value, pos lex.SrcPos) (Value, error)
	Min    func(a, b Value, pos lex.SrcPos) (Value, error)
	Max    func(a, b Value, pos lex.SrcPos) (Value, error)
	Format func(a Value) string
}

var typeVTable = [...]TypeOps{
	KindInt: {
		Add: func(a, b Value, pos lex.SrcPos) (Value, error) {
			r, err := checkedAdd(a.Int, b.Int, pos)
			return IntVal(r), err
		},
		Sub: func(a, b Value, pos lex.SrcPos) (Value, error) {
			r, err := checkedSub(a.Int, b.Int, pos)
			return IntVal(r), err
		},
		Mul: func(a, b Value, pos lex.SrcPos) (Value, error) {
			r, err := checkedMul(a.Int, b.Int, pos)
			return IntVal(r), err
		},
		Div: func(a, b Value, pos lex.SrcPos) (Value, error) {
			r, err := checkedDiv(a.Int, b.Int, pos)
			return IntVal(r), err
		},
		Mod: func(a, b Value, pos lex.SrcPos) (Value, error) {
			r, err := checkedMod(a.Int, b.Int, pos)
			return IntVal(r), err
		},
		Neg: func(a Value, pos lex.SrcPos) (Value, error) {
			if a.Int == math.MinInt64 {
				return Value{}, newRuntimeError(pos, "integer overflow in unary negation")
			}
			return IntVal(-a.Int), nil
		},
		Not: unsupportedUnary("!", "int"),
		Eq:  func(a, b Value, _ lex.SrcPos) (Value, error) { return BoolVal(a.Int == b.Int), nil },
		Neq: func(a, b Value, _ lex.SrcPos) (Value, error) { return BoolVal(a.Int != b.Int), nil },
		Lt:  func(a, b Value, _ lex.SrcPos) (Value, error) { return BoolVal(a.Int < b.Int), nil },
		Lte: func(a, b Value, _ lex.SrcPos) (Value, error) { return BoolVal(a.Int <= b.Int), nil },
		Gt:  func(a, b Value, _ lex.SrcPos) (Value, error) { return BoolVal(a.Int > b.Int), nil },
		Gte: func(a, b Value, _ lex.SrcPos) (Value, error) { return BoolVal(a.Int >= b.Int), nil },
		Abs: func(a Value, pos lex.SrcPos) (Value, error) {
			if a.Int == math.MinInt64 {
				return Value{}, newRuntimeError(pos, "integer overflow in abs")
			}
			if a.Int < 0 {
				return IntVal(-a.Int), nil
			}
			return a, nil
		},
		Min:    func(a, b Value, _ lex.SrcPos) (Value, error) { return IntVal(min(a.Int, b.Int)), nil },
		Max:    func(a, b Value, _ lex.SrcPos) (Value, error) { return IntVal(max(a.Int, b.Int)), nil },
		Format: func(a Value) string { return strconv.FormatInt(a.Int, 10) },
	},

	KindFloat: {
		Add: func(a, b Value, pos lex.SrcPos) (Value, error) {
			return checkedFloat(a.Float+b.Float, pos, "addition")
		},
		Sub: func(a, b Value, pos lex.SrcPos) (Value, error) {
			return checkedFloat(a.Float-b.Float, pos, "subtraction")
		},
		Mul: func(a, b Value, pos lex.SrcPos) (Value, error) {
			return checkedFloat(a.Float*b.Float, pos, "multiplication")
		},
		Div: func(a, b Value, pos lex.SrcPos) (Value, error) {
			if b.Float == 0.0 {
				return Value{}, newRuntimeError(pos, "division by zero")
			}
			return checkedFloat(a.Float/b.Float, pos, "division")
		},
		Mod: unsupportedBinary("%", "float"),
		Neg: func(a Value, _ lex.SrcPos) (Value, error) { return FloatVal(-a.Float), nil },
		Not: unsupportedUnary("!", "float"),
		Eq:  func(a, b Value, _ lex.SrcPos) (Value, error) { return BoolVal(a.Float == b.Float), nil },
		Neq: func(a, b Value, _ lex.SrcPos) (Value, error) { return BoolVal(a.Float != b.Float), nil },
		Lt:  func(a, b Value, _ lex.SrcPos) (Value, error) { return BoolVal(a.Float < b.Float), nil },
		Lte: func(a, b Value, _ lex.SrcPos) (Value, error) { return BoolVal(a.Float <= b.Float), nil },
		Gt:  func(a, b Value, _ lex.SrcPos) (Value, error) { return BoolVal(a.Float > b.Float), nil },
		Gte: func(a, b Value, _ lex.SrcPos) (Value, error) { return BoolVal(a.Float >= b.Float), nil },
		Abs: func(a Value, _ lex.SrcPos) (Value, error) { return FloatVal(math.Abs(a.Float)), nil },
		Min: func(a, b Value, _ lex.SrcPos) (Value, error) {
			if a.Float < b.Float {
				return a, nil
			}
			return b, nil
		},
		Max: func(a, b Value, _ lex.SrcPos) (Value, error) {
			if a.Float > b.Float {
				return a, nil
			}
			return b, nil
		},
		Format: formatFloat,
	},

	KindBool: {
		Add:    unsupportedBinary("+", "bool"),
		Sub:    unsupportedBinary("-", "bool"),
		Mul:    unsupportedBinary("*", "bool"),
		Div:    unsupportedBinary("/", "bool"),
		Mod:    unsupportedBinary("%", "bool"),
		Neg:    unsupportedUnary("-", "bool"),
		Not:    func(a Value, _ lex.SrcPos) (Value, error) { return BoolVal(!a.Bool), nil },
		Eq:     func(a, b Value, _ lex.SrcPos) (Value, error) { return BoolVal(a.Bool == b.Bool), nil },
		Neq:    func(a, b Value, _ lex.SrcPos) (Value, error) { return BoolVal(a.Bool != b.Bool), nil },
		Lt:     unsupportedBinary("<", "bool"),
		Lte:    unsupportedBinary("<=", "bool"),
		Gt:     unsupportedBinary(">", "bool"),
		Gte:    unsupportedBinary(">=", "bool"),
		Abs:    unsupportedUnary("abs", "bool"),
		Min:    unsupportedBinary("min", "bool"),
		Max:    unsupportedBinary("max", "bool"),
		Format: func(a Value) string { return strconv.FormatBool(a.Bool) },
	},

	KindString: {
		Add:    func(a, b Value, _ lex.SrcPos) (Value, error) { return StringVal(a.Str + b.Str), nil },
		Sub:    unsupportedBinary("-", "string"),
		Mul:    unsupportedBinary("*", "string"),
		Div:    unsupportedBinary("/", "string"),
		Mod:    unsupportedBinary("%", "string"),
		Neg:    unsupportedUnary("-", "string"),
		Not:    unsupportedUnary("!", "string"),
		Eq:     func(a, b Value, _ lex.SrcPos) (Value, error) { return BoolVal(a.Str == b.Str), nil },
		Neq:    func(a, b Value, _ lex.SrcPos) (Value, error) { return BoolVal(a.Str != b.Str), nil },
		Lt:     func(a, b Value, _ lex.SrcPos) (Value, error) { return BoolVal(a.Str < b.Str), nil },
		Lte:    func(a, b Value, _ lex.SrcPos) (Value, error) { return BoolVal(a.Str <= b.Str), nil },
		Gt:     func(a, b Value, _ lex.SrcPos) (Value, error) { return BoolVal(a.Str > b.Str), nil },
		Gte:    func(a, b Value, _ lex.SrcPos) (Value, error) { return BoolVal(a.Str >= b.Str), nil },
		Abs:    unsupportedUnary("abs", "string"),
		Min:    unsupportedBinary("min", "string"),
		Max:    unsupportedBinary("max", "string"),
		Format: func(a Value) string { return a.Str },
	},

	KindArray: {
		Add: unsupportedBinary("+", "array"),
		Sub: unsupportedBinary("-", "array"),
		Mul: unsupportedBinary("*", "array"),
		Div: unsupportedBinary("/", "array"),
		Mod: unsupportedBinary("%", "array"),
		Neg: unsupportedUnary("-", "array"),
		Not: unsupportedUnary("!", "array"),
		Eq:  unsupportedBinary("==", "array"),
		Neq: unsupportedBinary("!=", "array"),
		Lt:  unsupportedBinary("<", "array"),
		Lte: unsupportedBinary("<=", "array"),
		Gt:  unsupportedBinary(">", "array"),
		Gte: unsupportedBinary(">=", "array"),
		Abs: unsupportedUnary("abs", "array"),
		Min: unsupportedBinary("min", "array"),
		Max: unsupportedBinary("max", "array"),
	},
}

func init() {
	typeVTable[KindArray].Format = formatArray
}

func (v Value) Ops() *TypeOps {
	return &typeVTable[v.Kind]
}

func checkedFloat(res float64, pos lex.SrcPos, op string) (Value, error) {
	if math.IsNaN(res) || math.IsInf(res, 0) {
		return Value{}, newRuntimeError(pos, "floating-point overflow or NaN in %s", op)
	}
	return FloatVal(res), nil
}

func formatFloat(a Value) string {
	f := a.Float
	if f == 0 {
		f = 0
	}
	s := strconv.FormatFloat(f, 'G', -1, 64)
	if !strings.ContainsAny(s, ".E") {
		s += ".0"
	}
	return s
}

func formatArray(a Value) string {
	if a.Arr == nil || len(*a.Arr) == 0 {
		return "[]"
	}
	var sb strings.Builder
	sb.WriteByte('[')
	for i, elem := range *a.Arr {
		if i > 0 {
			sb.WriteByte(' ')
		}
		sb.WriteString(elem.Ops().Format(elem))
	}
	sb.WriteByte(']')
	return sb.String()
}

func unsupportedUnary(op, kind string) func(Value, lex.SrcPos) (Value, error) {
	return func(_ Value, pos lex.SrcPos) (Value, error) {
		return Value{}, newRuntimeError(pos, "unsupported operator %q for %s", op, kind)
	}
}

func unsupportedBinary(op, kind string) func(Value, Value, lex.SrcPos) (Value, error) {
	return func(_, _ Value, pos lex.SrcPos) (Value, error) {
		return Value{}, newRuntimeError(pos, "unsupported operator %q for %s", op, kind)
	}
}
