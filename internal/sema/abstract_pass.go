package sema

import (
	"fmt"

	"compiler/internal/ast"
	"compiler/internal/lex"
)

type SemanticError struct {
	Pos lex.SrcPos
	Msg string
}

func (e *SemanticError) Error() string {
	return e.Pos.FormatError(e.Msg)
}

func newSemanticError(pos lex.SrcPos, format string, args ...any) error {
	return &SemanticError{Pos: pos, Msg: fmt.Sprintf(format, args...)}
}

type AbstractPass struct {
	self ast.Visitor
}

var _ ast.Visitor = (*AbstractPass)(nil)

func (p *AbstractPass) initSelf(self ast.Visitor) {
	p.self = self
}

func (p *AbstractPass) visit(node ast.Node) error {
	if node == nil {
		return nil
	}
	return node.Accept(p.self)
}

func (p *AbstractPass) VisitProgram(n *ast.Program) error {
	for _, d := range n.Decls {
		if err := p.visit(d); err != nil {
			return err
		}
	}
	return nil
}

func (p *AbstractPass) VisitTypeDecl(*ast.TypeDecl) error { return nil }

func (p *AbstractPass) VisitVarDecl(n *ast.VarDecl) error {
	return p.visit(n.Init)
}

func (p *AbstractPass) VisitFuncDecl(n *ast.FuncDecl) error {
	return p.visit(n.Body)
}

func (p *AbstractPass) VisitBlockStmt(n *ast.BlockStmt) error {
	for _, s := range n.Stmts {
		if err := p.visit(s); err != nil {
			return err
		}
	}
	return nil
}

func (p *AbstractPass) VisitIfStmt(n *ast.IfStmt) error {
	if err := p.visit(n.Cond); err != nil {
		return err
	}
	if err := p.visit(n.Then); err != nil {
		return err
	}
	return p.visit(n.Else)
}

func (p *AbstractPass) VisitForStmt(n *ast.ForStmt) error {
	if err := p.visit(n.Init); err != nil {
		return err
	}
	if err := p.visit(n.Cond); err != nil {
		return err
	}
	if err := p.visit(n.Post); err != nil {
		return err
	}
	return p.visit(n.Body)
}

func (p *AbstractPass) VisitBreakStmt(*ast.BreakStmt) error       { return nil }
func (p *AbstractPass) VisitContinueStmt(*ast.ContinueStmt) error { return nil }

func (p *AbstractPass) VisitAssignStmt(n *ast.AssignStmt) error {
	if err := p.visit(n.Value); err != nil {
		return err
	}
	return p.visit(n.Target)
}

func (p *AbstractPass) VisitReturnStmt(n *ast.ReturnStmt) error {
	return p.visit(n.Value)
}

func (p *AbstractPass) VisitExprStmt(n *ast.ExprStmt) error {
	return p.visit(n.Expr)
}

func (p *AbstractPass) VisitIntLiteral(*ast.IntLiteral) error       { return nil }
func (p *AbstractPass) VisitFloatLiteral(*ast.FloatLiteral) error   { return nil }
func (p *AbstractPass) VisitBoolLiteral(*ast.BoolLiteral) error     { return nil }
func (p *AbstractPass) VisitStringLiteral(*ast.StringLiteral) error { return nil }
func (p *AbstractPass) VisitIdentExpr(*ast.IdentExpr) error         { return nil }

func (p *AbstractPass) VisitArrayLiteral(n *ast.ArrayLiteral) error {
	for _, el := range n.Elements {
		if err := p.visit(el); err != nil {
			return err
		}
	}
	return nil
}

func (p *AbstractPass) VisitMakeExpr(n *ast.MakeExpr) error {
	return p.visit(n.Len)
}

func (p *AbstractPass) VisitIndexExpr(n *ast.IndexExpr) error {
	if err := p.visit(n.Target); err != nil {
		return err
	}
	return p.visit(n.Index)
}

func (p *AbstractPass) VisitUnaryExpr(n *ast.UnaryExpr) error {
	return p.visit(n.Operand)
}

func (p *AbstractPass) VisitBinaryExpr(n *ast.BinaryExpr) error {
	if err := p.visit(n.Left); err != nil {
		return err
	}
	return p.visit(n.Right)
}

func (p *AbstractPass) VisitCallExpr(n *ast.CallExpr) error {
	for _, arg := range n.Args {
		if err := p.visit(arg); err != nil {
			return err
		}
	}
	return nil
}
