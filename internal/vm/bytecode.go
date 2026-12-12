package vm

import "compiler/internal/lex"

type OpCode uint8

const (
	OpPushInt OpCode = iota
	OpPushFloat
	OpPushBool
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
	OpCall
	OpReturn
	OpReturnVal
	OpHalt
	OpCallPrintln
	OpCallReadInt
	OpCallReadFloat
	OpCallAbs
	OpCallMin
	OpCallMax
	OpCallToFloat
	OpCallToInt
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
	NumGlobals int
}
