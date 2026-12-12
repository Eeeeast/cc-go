package ast

import "compiler/internal/lex"

type ValType uint8

const (
	TypeVoid ValType = iota
	TypeInt
	TypeFloat
	TypeBool
)

func (t ValType) String() string {
	switch t {
	case TypeInt:
		return "int"
	case TypeFloat:
		return "float"
	case TypeBool:
		return "bool"
	default:
		return "void"
	}
}

func (t ValType) IsNumeric() bool {
	return t == TypeInt || t == TypeFloat
}

func ParseValType(name string) (ValType, bool) {
	switch name {
	case "int":
		return TypeInt, true
	case "float":
		return TypeFloat, true
	case "bool":
		return TypeBool, true
	default:
		return TypeVoid, false
	}
}

type Node interface {
	Pos() lex.SrcPos
	Accept(v Visitor) error
}

type Expr interface {
	Node
	exprNode()
	ExprType() ValType
}

type Stmt interface {
	Node
	stmtNode()
}

type Decl interface {
	Node
	declNode()
}

type Visitor interface {
	VisitProgram(n *Program) error
	VisitVarDecl(n *VarDecl) error
	VisitFuncDecl(n *FuncDecl) error
	VisitBlockStmt(n *BlockStmt) error
	VisitIfStmt(n *IfStmt) error
	VisitForStmt(n *ForStmt) error
	VisitBreakStmt(n *BreakStmt) error
	VisitContinueStmt(n *ContinueStmt) error
	VisitAssignStmt(n *AssignStmt) error
	VisitReturnStmt(n *ReturnStmt) error
	VisitExprStmt(n *ExprStmt) error
	VisitIntLiteral(n *IntLiteral) error
	VisitFloatLiteral(n *FloatLiteral) error
	VisitBoolLiteral(n *BoolLiteral) error
	VisitIdentExpr(n *IdentExpr) error
	VisitUnaryExpr(n *UnaryExpr) error
	VisitBinaryExpr(n *BinaryExpr) error
	VisitCallExpr(n *CallExpr) error
}

type Program struct {
	Decls  []Decl
	SrcPos lex.SrcPos
}

func (n *Program) Pos() lex.SrcPos        { return n.SrcPos }
func (n *Program) Accept(v Visitor) error { return v.VisitProgram(n) }

type VarDecl struct {
	Name   string
	Type   string
	Init   Expr
	SrcPos lex.SrcPos

	ValType  ValType
	Slot     int
	IsGlobal bool
}

func (n *VarDecl) Pos() lex.SrcPos        { return n.SrcPos }
func (n *VarDecl) Accept(v Visitor) error { return v.VisitVarDecl(n) }
func (n *VarDecl) declNode()              {}
func (n *VarDecl) stmtNode()              {}

type Param struct {
	Name   string
	Type   string
	SrcPos lex.SrcPos

	ValType ValType
	Slot    int
}

type FuncDecl struct {
	Name       string
	Params     []Param
	ReturnType string
	Body       *BlockStmt
	SrcPos     lex.SrcPos

	RetType   ValType
	FuncIndex int
	NumLocals int
}

func (n *FuncDecl) Pos() lex.SrcPos        { return n.SrcPos }
func (n *FuncDecl) Accept(v Visitor) error { return v.VisitFuncDecl(n) }
func (n *FuncDecl) declNode()              {}

type BlockStmt struct {
	Stmts  []Stmt
	SrcPos lex.SrcPos
}

func (n *BlockStmt) Pos() lex.SrcPos        { return n.SrcPos }
func (n *BlockStmt) Accept(v Visitor) error { return v.VisitBlockStmt(n) }
func (n *BlockStmt) stmtNode()              {}

type IfStmt struct {
	Cond   Expr
	Then   *BlockStmt
	Else   Stmt
	SrcPos lex.SrcPos
}

func (n *IfStmt) Pos() lex.SrcPos        { return n.SrcPos }
func (n *IfStmt) Accept(v Visitor) error { return v.VisitIfStmt(n) }
func (n *IfStmt) stmtNode()              {}

type ForStmt struct {
	Init   Stmt
	Cond   Expr
	Post   Stmt
	Body   *BlockStmt
	SrcPos lex.SrcPos
}

func (n *ForStmt) Pos() lex.SrcPos        { return n.SrcPos }
func (n *ForStmt) Accept(v Visitor) error { return v.VisitForStmt(n) }
func (n *ForStmt) stmtNode()              {}

type BreakStmt struct {
	SrcPos lex.SrcPos
}

func (n *BreakStmt) Pos() lex.SrcPos        { return n.SrcPos }
func (n *BreakStmt) Accept(v Visitor) error { return v.VisitBreakStmt(n) }
func (n *BreakStmt) stmtNode()              {}

type ContinueStmt struct {
	SrcPos lex.SrcPos
}

func (n *ContinueStmt) Pos() lex.SrcPos        { return n.SrcPos }
func (n *ContinueStmt) Accept(v Visitor) error { return v.VisitContinueStmt(n) }
func (n *ContinueStmt) stmtNode()              {}

type AssignStmt struct {
	Name   string
	Value  Expr
	SrcPos lex.SrcPos

	ValType  ValType
	Slot     int
	IsGlobal bool
}

func (n *AssignStmt) Pos() lex.SrcPos        { return n.SrcPos }
func (n *AssignStmt) Accept(v Visitor) error { return v.VisitAssignStmt(n) }
func (n *AssignStmt) stmtNode()              {}

type ReturnStmt struct {
	Value  Expr // nil для пустого `return;`
	SrcPos lex.SrcPos
}

func (n *ReturnStmt) Pos() lex.SrcPos        { return n.SrcPos }
func (n *ReturnStmt) Accept(v Visitor) error { return v.VisitReturnStmt(n) }
func (n *ReturnStmt) stmtNode()              {}

type ExprStmt struct {
	Expr    Expr
	SrcPos  lex.SrcPos
	SemiPos lex.SrcPos
}

func (n *ExprStmt) Pos() lex.SrcPos        { return n.SrcPos }
func (n *ExprStmt) Accept(v Visitor) error { return v.VisitExprStmt(n) }
func (n *ExprStmt) stmtNode()              {}

type IntLiteral struct {
	Value   int64
	SrcPos  lex.SrcPos
	ValType ValType
}

func (n *IntLiteral) Pos() lex.SrcPos        { return n.SrcPos }
func (n *IntLiteral) Accept(v Visitor) error { return v.VisitIntLiteral(n) }
func (n *IntLiteral) exprNode()              {}
func (n *IntLiteral) ExprType() ValType      { return n.ValType }

type FloatLiteral struct {
	Value   float64
	SrcPos  lex.SrcPos
	ValType ValType
}

func (n *FloatLiteral) Pos() lex.SrcPos        { return n.SrcPos }
func (n *FloatLiteral) Accept(v Visitor) error { return v.VisitFloatLiteral(n) }
func (n *FloatLiteral) exprNode()              {}
func (n *FloatLiteral) ExprType() ValType      { return n.ValType }

type BoolLiteral struct {
	Value   bool
	SrcPos  lex.SrcPos
	ValType ValType
}

func (n *BoolLiteral) Pos() lex.SrcPos        { return n.SrcPos }
func (n *BoolLiteral) Accept(v Visitor) error { return v.VisitBoolLiteral(n) }
func (n *BoolLiteral) exprNode()              {}
func (n *BoolLiteral) ExprType() ValType      { return n.ValType }

type IdentExpr struct {
	Name   string
	SrcPos lex.SrcPos

	ValType  ValType
	Slot     int
	IsGlobal bool
}

func (n *IdentExpr) Pos() lex.SrcPos        { return n.SrcPos }
func (n *IdentExpr) Accept(v Visitor) error { return v.VisitIdentExpr(n) }
func (n *IdentExpr) exprNode()              {}
func (n *IdentExpr) ExprType() ValType      { return n.ValType }

type UnaryExpr struct {
	Op      lex.TokenType
	Operand Expr
	SrcPos  lex.SrcPos
	ValType ValType
}

func (n *UnaryExpr) Pos() lex.SrcPos        { return n.SrcPos }
func (n *UnaryExpr) Accept(v Visitor) error { return v.VisitUnaryExpr(n) }
func (n *UnaryExpr) exprNode()              {}
func (n *UnaryExpr) ExprType() ValType      { return n.ValType }

type BinaryExpr struct {
	Op      lex.TokenType
	Left    Expr
	Right   Expr
	SrcPos  lex.SrcPos
	ValType ValType
}

func (n *BinaryExpr) Pos() lex.SrcPos        { return n.SrcPos }
func (n *BinaryExpr) Accept(v Visitor) error { return v.VisitBinaryExpr(n) }
func (n *BinaryExpr) exprNode()              {}
func (n *BinaryExpr) ExprType() ValType      { return n.ValType }

type CallExpr struct {
	Callee        string
	Args          []Expr
	Parenthesized bool
	SrcPos        lex.SrcPos

	ValType   ValType
	IsBuiltin bool
	FuncIndex int
}

func (n *CallExpr) Pos() lex.SrcPos        { return n.SrcPos }
func (n *CallExpr) Accept(v Visitor) error { return v.VisitCallExpr(n) }
func (n *CallExpr) exprNode()              {}
func (n *CallExpr) ExprType() ValType      { return n.ValType }
