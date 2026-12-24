package vm

import "compiler/internal/lex"

type OpCode uint8

const (
	OpPushInt OpCode = iota
	OpPushFloat
	OpPushBool
	OpPushString
	OpPushDefault
	OpDup
	OpPop
	OpAdd
	OpSub
	OpMul
	OpDiv
	OpMod
	OpNeg
	OpNot
	OpEq
	OpNeq
	OpLt
	OpLte
	OpGt
	OpGte
	OpJump
	OpJumpIfFalse
	OpJumpIfTrue
	OpLoadGlobal
	OpStoreGlobal
	OpLoadLocal
	OpStoreLocal
	OpMakeArray
	OpNewArray
	OpIndexGet
	OpIndexSet
	OpCall
	OpReturn
	OpReturnVal
	OpHalt
	OpCallPrintln
	OpCallReadInt
	OpCallReadFloat
	OpCallReadLine
	OpCallAbs
	OpCallMin
	OpCallMax
	OpCallToFloat
	OpCallToInt
	OpCallToString
	OpCallLen
	OpCallSubstr
	OpCallAppend
)

type Instruction struct {
	Op  OpCode
	Arg int64
	Pos lex.SrcPos
}

type FuncInfo struct {
	Name      string
	Addr      int
	Arity     int
	NumLocals int
}

type Program struct {
	Code       []Instruction
	Functions  []FuncInfo
	Strings    []string
	NumGlobals int
}
