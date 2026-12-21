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
		err := p.visit(d)
		if err != nil {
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
		err := p.visit(s)
		if err != nil {
			return err
		}
	}
	return nil
}

func (p *AbstractPass) VisitIfStmt(n *ast.IfStmt) error {
	err := p.visit(n.Cond)
	if err != nil {
		return err
	}
	err = p.visit(n.Then)
	if err != nil {
		return err
	}
	return p.visit(n.Else)
}

func (p *AbstractPass) VisitForStmt(n *ast.ForStmt) error {
	err := p.visit(n.Init)
	if err != nil {
		return err
	}
	err = p.visit(n.Cond)
	if err != nil {
		return err
	}
	err = p.visit(n.Post)
	if err != nil {
		return err
	}
	return p.visit(n.Body)
}

func (p *AbstractPass) VisitBreakStmt(*ast.BreakStmt) error       { return nil }
func (p *AbstractPass) VisitContinueStmt(*ast.ContinueStmt) error { return nil }

func (p *AbstractPass) VisitAssignStmt(n *ast.AssignStmt) error {
	err := p.visit(n.Value)
	if err != nil {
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
		err := p.visit(el)
		if err != nil {
			return err
		}
	}
	return nil
}

func (p *AbstractPass) VisitMakeExpr(n *ast.MakeExpr) error {
	return p.visit(n.Len)
}

func (p *AbstractPass) VisitIndexExpr(n *ast.IndexExpr) error {
	err := p.visit(n.Target)
	if err != nil {
		return err
	}
	return p.visit(n.Index)
}

func (p *AbstractPass) VisitUnaryExpr(n *ast.UnaryExpr) error {
	return p.visit(n.Operand)
}

func (p *AbstractPass) VisitBinaryExpr(n *ast.BinaryExpr) error {
	err := p.visit(n.Left)
	if err != nil {
		return err
	}
	return p.visit(n.Right)
}

func (p *AbstractPass) VisitCallExpr(n *ast.CallExpr) error {
	for _, arg := range n.Args {
		err := p.visit(arg)
		if err != nil {
			return err
		}
	}
	return nil
}
