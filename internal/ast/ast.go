package ast

import "compiler/internal/lex"

type TypeKind uint8

const (
	TypeVoid TypeKind = iota
	TypeInt
	TypeFloat
	TypeBool
	TypeString
	TypeArray
)

type Type struct {
	Kind TypeKind
	Elem *Type
}

var (
	VoidType   = &Type{Kind: TypeVoid}
	IntType    = &Type{Kind: TypeInt}
	FloatType  = &Type{Kind: TypeFloat}
	BoolType   = &Type{Kind: TypeBool}
	StringType = &Type{Kind: TypeString}
)

func ArrayOf(elem *Type) *Type {
	return &Type{Kind: TypeArray, Elem: elem}
}

func (t *Type) String() string {
	if t == nil {
		return "void"
	}
	switch t.Kind {
	case TypeInt:
		return "int"
	case TypeFloat:
		return "float"
	case TypeBool:
		return "bool"
	case TypeString:
		return "string"
	case TypeArray:
		return "[]" + t.Elem.String()
	default:
		return "void"
	}
}

func (t *Type) IsNumeric() bool {
	return t != nil && (t.Kind == TypeInt || t.Kind == TypeFloat)
}

func (t *Type) IsVoid() bool {
	return t == nil || t.Kind == TypeVoid
}

func (t *Type) Equal(other *Type) bool {
	if t == other {
		return true
	}
	if t == nil || other == nil {
		return false
	}
	if t.Kind != other.Kind {
		return false
	}
	if t.Kind == TypeArray {
		return t.Elem.Equal(other.Elem)
	}
	return true
}

func ParsePrimitiveType(name string) (*Type, bool) {
	switch name {
	case "int":
		return IntType, true
	case "float":
		return FloatType, true
	case "bool":
		return BoolType, true
	case "string":
		return StringType, true
	default:
		return VoidType, false
	}
}

type TypeRef struct {
	Name   string
	Elem   *TypeRef
	SrcPos lex.SrcPos
}

func (r *TypeRef) String() string {
	if r == nil {
		return ""
	}
	if r.Elem != nil {
		return "[]" + r.Elem.String()
	}
	return r.Name
}

type Node interface {
	Pos() lex.SrcPos
	Accept(v Visitor) error
}

type Expr interface {
	Node
	exprNode()
	ExprType() *Type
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
	VisitTypeDecl(n *TypeDecl) error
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
	VisitStringLiteral(n *StringLiteral) error
	VisitArrayLiteral(n *ArrayLiteral) error
	VisitMakeExpr(n *MakeExpr) error
	VisitIndexExpr(n *IndexExpr) error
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

type TypeDecl struct {
	Name   string
	Type   *TypeRef
	SrcPos lex.SrcPos
}

func (n *TypeDecl) Pos() lex.SrcPos        { return n.SrcPos }
func (n *TypeDecl) Accept(v Visitor) error { return v.VisitTypeDecl(n) }
func (n *TypeDecl) declNode()              {}

type VarDecl struct {
	Name   string
	Type   *TypeRef
	Init   Expr
	SrcPos lex.SrcPos

	ValType  *Type
	Slot     int
	IsGlobal bool
}

func (n *VarDecl) Pos() lex.SrcPos        { return n.SrcPos }
func (n *VarDecl) Accept(v Visitor) error { return v.VisitVarDecl(n) }
func (n *VarDecl) declNode()              {}
func (n *VarDecl) stmtNode()              {}

type Param struct {
	Name   string
	Type   *TypeRef
	SrcPos lex.SrcPos

	ValType *Type
	Slot    int
}

type FuncDecl struct {
	Name       string
	Params     []Param
	ReturnType *TypeRef
	Body       *BlockStmt
	SrcPos     lex.SrcPos

	RetType   *Type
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
	Target Expr // *IdentExpr или *IndexExpr
	Value  Expr
	SrcPos lex.SrcPos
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
	ValType *Type
}

func (n *IntLiteral) Pos() lex.SrcPos        { return n.SrcPos }
func (n *IntLiteral) Accept(v Visitor) error { return v.VisitIntLiteral(n) }
func (n *IntLiteral) exprNode()              {}
func (n *IntLiteral) ExprType() *Type        { return n.ValType }

type FloatLiteral struct {
	Value   float64
	SrcPos  lex.SrcPos
	ValType *Type
}

func (n *FloatLiteral) Pos() lex.SrcPos        { return n.SrcPos }
func (n *FloatLiteral) Accept(v Visitor) error { return v.VisitFloatLiteral(n) }
func (n *FloatLiteral) exprNode()              {}
func (n *FloatLiteral) ExprType() *Type        { return n.ValType }

type BoolLiteral struct {
	Value   bool
	SrcPos  lex.SrcPos
	ValType *Type
}

func (n *BoolLiteral) Pos() lex.SrcPos        { return n.SrcPos }
func (n *BoolLiteral) Accept(v Visitor) error { return v.VisitBoolLiteral(n) }
func (n *BoolLiteral) exprNode()              {}
func (n *BoolLiteral) ExprType() *Type        { return n.ValType }

type StringLiteral struct {
	Value   string
	SrcPos  lex.SrcPos
	ValType *Type
}

func (n *StringLiteral) Pos() lex.SrcPos        { return n.SrcPos }
func (n *StringLiteral) Accept(v Visitor) error { return v.VisitStringLiteral(n) }
func (n *StringLiteral) exprNode()              {}
func (n *StringLiteral) ExprType() *Type        { return n.ValType }

type ArrayLiteral struct {
	Type     *TypeRef
	Elements []Expr
	SrcPos   lex.SrcPos
	ValType  *Type
}

func (n *ArrayLiteral) Pos() lex.SrcPos        { return n.SrcPos }
func (n *ArrayLiteral) Accept(v Visitor) error { return v.VisitArrayLiteral(n) }
func (n *ArrayLiteral) exprNode()              {}
func (n *ArrayLiteral) ExprType() *Type        { return n.ValType }

type MakeExpr struct {
	Type    *TypeRef
	Len     Expr
	SrcPos  lex.SrcPos
	ValType *Type
}

func (n *MakeExpr) Pos() lex.SrcPos        { return n.SrcPos }
func (n *MakeExpr) Accept(v Visitor) error { return v.VisitMakeExpr(n) }
func (n *MakeExpr) exprNode()              {}
func (n *MakeExpr) ExprType() *Type        { return n.ValType }

type IndexExpr struct {
	Target  Expr
	Index   Expr
	SrcPos  lex.SrcPos
	ValType *Type
}

func (n *IndexExpr) Pos() lex.SrcPos        { return n.SrcPos }
func (n *IndexExpr) Accept(v Visitor) error { return v.VisitIndexExpr(n) }
func (n *IndexExpr) exprNode()              {}
func (n *IndexExpr) ExprType() *Type        { return n.ValType }

type IdentExpr struct {
	Name   string
	SrcPos lex.SrcPos

	ValType  *Type
	Slot     int
	IsGlobal bool
}

func (n *IdentExpr) Pos() lex.SrcPos        { return n.SrcPos }
func (n *IdentExpr) Accept(v Visitor) error { return v.VisitIdentExpr(n) }
func (n *IdentExpr) exprNode()              {}
func (n *IdentExpr) ExprType() *Type        { return n.ValType }

type UnaryExpr struct {
	Op      lex.TokenType
	Operand Expr
	SrcPos  lex.SrcPos
	ValType *Type
}

func (n *UnaryExpr) Pos() lex.SrcPos        { return n.SrcPos }
func (n *UnaryExpr) Accept(v Visitor) error { return v.VisitUnaryExpr(n) }
func (n *UnaryExpr) exprNode()              {}
func (n *UnaryExpr) ExprType() *Type        { return n.ValType }

type BinaryExpr struct {
	Op      lex.TokenType
	Left    Expr
	Right   Expr
	SrcPos  lex.SrcPos
	ValType *Type
}

func (n *BinaryExpr) Pos() lex.SrcPos        { return n.SrcPos }
func (n *BinaryExpr) Accept(v Visitor) error { return v.VisitBinaryExpr(n) }
func (n *BinaryExpr) exprNode()              {}
func (n *BinaryExpr) ExprType() *Type        { return n.ValType }

type CallExpr struct {
	Callee string
	Args   []Expr
	SrcPos lex.SrcPos

	ValType   *Type
	IsBuiltin bool
	FuncIndex int
}

func (n *CallExpr) Pos() lex.SrcPos        { return n.SrcPos }
func (n *CallExpr) Accept(v Visitor) error { return v.VisitCallExpr(n) }
func (n *CallExpr) exprNode()              {}
func (n *CallExpr) ExprType() *Type        { return n.ValType }
