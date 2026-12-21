package codegen

import (
	"errors"
	"fmt"
	"math"

	"compiler/internal/ast"
	"compiler/internal/lex"
	"compiler/internal/sema"
	"compiler/internal/vm"
)

var (
	errUnexpectedUnaryOp  = errors.New("unexpected unary op")
	errUnexpectedBinaryOp = errors.New("unexpected binary op")
	errInvalidAssign      = errors.New("invalid assignment target")
	errUnexpectedBuiltin  = errors.New("unexpected builtin function")
)

type loopContext struct {
	breakJumps    []int
	continueJumps []int
}

type vmCodegen struct {
	code      []vm.Instruction
	fnInfos   []vm.FuncInfo
	strings   []string
	stringIdx map[string]int
	sem       *sema.Result
	loops     []loopContext
}

var _ ast.Visitor = (*vmCodegen)(nil)

func Generate(prog *ast.Program, sem *sema.Result) (*vm.Program, error) {
	g := &vmCodegen{
		sem:       sem,
		fnInfos:   make([]vm.FuncInfo, sem.FuncCount),
		stringIdx: make(map[string]int),
	}
	err := prog.Accept(g)
	if err != nil {
		return nil, err
	}
	return &vm.Program{
		Code:       g.code,
		Functions:  g.fnInfos,
		Strings:    g.strings,
		NumGlobals: sem.NumGlobals,
	}, nil
}

func (g *vmCodegen) addString(s string) int {
	if idx, ok := g.stringIdx[s]; ok {
		return idx
	}
	idx := len(g.strings)
	g.strings = append(g.strings, s)
	g.stringIdx[s] = idx
	return idx
}

func (g *vmCodegen) emit(op vm.OpCode, arg int64, pos lex.SrcPos) int {
	idx := len(g.code)
	g.code = append(g.code, vm.Instruction{Op: op, Arg: arg, Pos: pos})
	return idx
}

func (g *vmCodegen) patchJump(idx int, target int) {
	g.code[idx].Arg = int64(target)
}

func astTypeToVMKind(t *ast.Type) vm.ValueKind {
	switch t.Kind {
	case ast.TypeFloat:
		return vm.KindFloat
	case ast.TypeBool:
		return vm.KindBool
	case ast.TypeString:
		return vm.KindString
	case ast.TypeArray:
		return vm.KindArray
	default:
		return vm.KindInt
	}
}

func (g *vmCodegen) emitDefaultValue(vt *ast.Type, pos lex.SrcPos) {
	switch vt.Kind {
	case ast.TypeInt:
		g.emit(vm.OpPushInt, 0, pos)
	case ast.TypeFloat:
		g.emit(vm.OpPushFloat, int64(math.Float64bits(0.0)), pos)
	case ast.TypeBool:
		g.emit(vm.OpPushBool, 0, pos)
	case ast.TypeString:
		g.emit(vm.OpPushString, int64(g.addString("")), pos)
	case ast.TypeArray:
		g.emit(vm.OpNewArray, 0, pos)
	}
}

func (g *vmCodegen) VisitProgram(n *ast.Program) error {
	var globalVars []*ast.VarDecl
	var funcDecls []*ast.FuncDecl

	for _, decl := range n.Decls {
		switch d := decl.(type) {
		case *ast.VarDecl:
			globalVars = append(globalVars, d)
		case *ast.FuncDecl:
			g.fnInfos[d.FuncIndex] = vm.FuncInfo{
				Name:      d.Name,
				Arity:     len(d.Params),
				NumLocals: d.NumLocals,
			}
			funcDecls = append(funcDecls, d)
		}
	}

	for _, gv := range globalVars {
		err := gv.Accept(g)
		if err != nil {
			return err
		}
	}
	g.emit(vm.OpCall, int64(g.sem.MainIndex), n.SrcPos)
	g.emit(vm.OpHalt, 0, n.SrcPos)

	for _, fn := range funcDecls {
		err := fn.Accept(g)
		if err != nil {
			return err
		}
	}
	return nil
}

func (g *vmCodegen) VisitTypeDecl(*ast.TypeDecl) error {
	return nil
}

func (g *vmCodegen) VisitVarDecl(n *ast.VarDecl) error {
	if n.Init != nil {
		err := n.Init.Accept(g)
		if err != nil {
			return err
		}
	} else {
		g.emitDefaultValue(n.ValType, n.SrcPos)
	}
	if n.IsGlobal {
		g.emit(vm.OpStoreGlobal, int64(n.Slot), n.SrcPos)
	} else {
		g.emit(vm.OpStoreLocal, int64(n.Slot), n.SrcPos)
	}
	return nil
}

func (g *vmCodegen) VisitFuncDecl(n *ast.FuncDecl) error {
	g.fnInfos[n.FuncIndex].Addr = len(g.code)
	err := n.Body.Accept(g)
	if err != nil {
		return err
	}
	if n.RetType.IsVoid() {
		g.emit(vm.OpReturn, 0, n.Body.SrcPos)
	}
	return nil
}

func (g *vmCodegen) VisitBlockStmt(n *ast.BlockStmt) error {
	for _, stmt := range n.Stmts {
		err := stmt.Accept(g)
		if err != nil {
			return err
		}
	}
	return nil
}

func (g *vmCodegen) VisitIfStmt(n *ast.IfStmt) error {
	err := n.Cond.Accept(g)
	if err != nil {
		return err
	}
	jumpToElse := g.emit(vm.OpJumpIfFalse, 0, n.Cond.Pos())
	err = n.Then.Accept(g)
	if err != nil {
		return err
	}
	if n.Else == nil {
		g.patchJump(jumpToElse, len(g.code))
		return nil
	}
	jumpToEnd := g.emit(vm.OpJump, 0, n.SrcPos)
	g.patchJump(jumpToElse, len(g.code))
	err = n.Else.Accept(g)
	if err != nil {
		return err
	}
	g.patchJump(jumpToEnd, len(g.code))
	return nil
}

func (g *vmCodegen) VisitForStmt(n *ast.ForStmt) error {
	if n.Init != nil {
		err := n.Init.Accept(g)
		if err != nil {
			return err
		}
	}

	condAddr := len(g.code)
	exitJump := -1
	if n.Cond != nil {
		err := n.Cond.Accept(g)
		if err != nil {
			return err
		}
		exitJump = g.emit(vm.OpJumpIfFalse, 0, n.Cond.Pos())
	}

	g.loops = append(g.loops, loopContext{})
	err := n.Body.Accept(g)
	if err != nil {
		return err
	}
	ctx := g.loops[len(g.loops)-1]
	g.loops = g.loops[:len(g.loops)-1]

	postAddr := len(g.code)
	for _, j := range ctx.continueJumps {
		g.patchJump(j, postAddr)
	}
	if n.Post != nil {
		err := n.Post.Accept(g)
		if err != nil {
			return err
		}
	}
	g.emit(vm.OpJump, int64(condAddr), n.SrcPos)

	endAddr := len(g.code)
	if exitJump >= 0 {
		g.patchJump(exitJump, endAddr)
	}
	for _, j := range ctx.breakJumps {
		g.patchJump(j, endAddr)
	}
	return nil
}

func (g *vmCodegen) VisitBreakStmt(n *ast.BreakStmt) error {
	j := g.emit(vm.OpJump, 0, n.SrcPos)
	top := &g.loops[len(g.loops)-1]
	top.breakJumps = append(top.breakJumps, j)
	return nil
}

func (g *vmCodegen) VisitContinueStmt(n *ast.ContinueStmt) error {
	j := g.emit(vm.OpJump, 0, n.SrcPos)
	top := &g.loops[len(g.loops)-1]
	top.continueJumps = append(top.continueJumps, j)
	return nil
}

func (g *vmCodegen) VisitAssignStmt(n *ast.AssignStmt) error {
	switch target := n.Target.(type) {
	case *ast.IdentExpr:
		err := n.Value.Accept(g)
		if err != nil {
			return err
		}
		if target.IsGlobal {
			g.emit(vm.OpStoreGlobal, int64(target.Slot), n.SrcPos)
		} else {
			g.emit(vm.OpStoreLocal, int64(target.Slot), n.SrcPos)
		}
		return nil
	case *ast.IndexExpr:
		err := target.Target.Accept(g)
		if err != nil {
			return err
		}
		err = target.Index.Accept(g)
		if err != nil {
			return err
		}
		err = n.Value.Accept(g)
		if err != nil {
			return err
		}
		g.emit(vm.OpIndexSet, 0, n.SrcPos)
		return nil
	default:
		return errInvalidAssign
	}
}

func (g *vmCodegen) VisitReturnStmt(n *ast.ReturnStmt) error {
	if n.Value == nil {
		g.emit(vm.OpReturn, 0, n.SrcPos)
		return nil
	}
	err := n.Value.Accept(g)
	if err != nil {
		return err
	}
	g.emit(vm.OpReturnVal, 0, n.SrcPos)
	return nil
}

func (g *vmCodegen) VisitExprStmt(n *ast.ExprStmt) error {
	err := n.Expr.Accept(g)
	if err != nil {
		return err
	}
	if !n.Expr.ExprType().IsVoid() {
		g.emit(vm.OpPop, 0, n.SemiPos)
	}
	return nil
}

func (g *vmCodegen) VisitIntLiteral(n *ast.IntLiteral) error {
	g.emit(vm.OpPushInt, n.Value, n.SrcPos)
	return nil
}

func (g *vmCodegen) VisitFloatLiteral(n *ast.FloatLiteral) error {
	g.emit(vm.OpPushFloat, int64(math.Float64bits(n.Value)), n.SrcPos)
	return nil
}

func (g *vmCodegen) VisitBoolLiteral(n *ast.BoolLiteral) error {
	var arg int64
	if n.Value {
		arg = 1
	}
	g.emit(vm.OpPushBool, arg, n.SrcPos)
	return nil
}

func (g *vmCodegen) VisitStringLiteral(n *ast.StringLiteral) error {
	g.emit(vm.OpPushString, int64(g.addString(n.Value)), n.SrcPos)
	return nil
}

func (g *vmCodegen) VisitArrayLiteral(n *ast.ArrayLiteral) error {
	for _, el := range n.Elements {
		err := el.Accept(g)
		if err != nil {
			return err
		}
	}
	g.emit(vm.OpNewArray, int64(len(n.Elements)), n.SrcPos)
	return nil
}

func (g *vmCodegen) VisitMakeExpr(n *ast.MakeExpr) error {
	err := n.Len.Accept(g)
	if err != nil {
		return err
	}
	g.emit(vm.OpMakeArray, int64(astTypeToVMKind(n.ValType.Elem)), n.SrcPos)
	return nil
}

func (g *vmCodegen) VisitIndexExpr(n *ast.IndexExpr) error {
	err := n.Target.Accept(g)
	if err != nil {
		return err
	}
	err = n.Index.Accept(g)
	if err != nil {
		return err
	}
	g.emit(vm.OpIndexGet, 0, n.SrcPos)
	return nil
}

func (g *vmCodegen) VisitIdentExpr(n *ast.IdentExpr) error {
	if n.IsGlobal {
		g.emit(vm.OpLoadGlobal, int64(n.Slot), n.SrcPos)
	} else {
		g.emit(vm.OpLoadLocal, int64(n.Slot), n.SrcPos)
	}
	return nil
}

func (g *vmCodegen) VisitUnaryExpr(n *ast.UnaryExpr) error {
	err := n.Operand.Accept(g)
	if err != nil {
		return err
	}
	switch n.Op {
	case lex.TokenMinus:
		g.emit(vm.OpNeg, 0, n.SrcPos)
	case lex.TokenNot:
		g.emit(vm.OpNot, 0, n.SrcPos)
	default:
		return fmt.Errorf("%w: %d", errUnexpectedUnaryOp, n.Op)
	}
	return nil
}

func (g *vmCodegen) VisitBinaryExpr(n *ast.BinaryExpr) error {
	if n.Op == lex.TokenAnd || n.Op == lex.TokenOr {
		err := n.Left.Accept(g)
		if err != nil {
			return err
		}
		g.emit(vm.OpDup, 0, n.SrcPos)
		jumpOp := vm.OpJumpIfFalse
		if n.Op == lex.TokenOr {
			jumpOp = vm.OpJumpIfTrue
		}
		endJump := g.emit(jumpOp, 0, n.SrcPos)
		g.emit(vm.OpPop, 0, n.SrcPos)
		err = n.Right.Accept(g)
		if err != nil {
			return err
		}
		g.patchJump(endJump, len(g.code))
		return nil
	}

	err := n.Left.Accept(g)
	if err != nil {
		return err
	}
	err = n.Right.Accept(g)
	if err != nil {
		return err
	}

	switch n.Op {
	case lex.TokenPlus:
		g.emit(vm.OpAdd, 0, n.SrcPos)
	case lex.TokenMinus:
		g.emit(vm.OpSub, 0, n.SrcPos)
	case lex.TokenStar:
		g.emit(vm.OpMul, 0, n.SrcPos)
	case lex.TokenSlash:
		g.emit(vm.OpDiv, 0, n.SrcPos)
	case lex.TokenPercent:
		g.emit(vm.OpMod, 0, n.SrcPos)
	case lex.TokenEq:
		g.emit(vm.OpEq, 0, n.SrcPos)
	case lex.TokenNotEq:
		g.emit(vm.OpNeq, 0, n.SrcPos)
	case lex.TokenLt:
		g.emit(vm.OpLt, 0, n.SrcPos)
	case lex.TokenLtEq:
		g.emit(vm.OpLte, 0, n.SrcPos)
	case lex.TokenGt:
		g.emit(vm.OpGt, 0, n.SrcPos)
	case lex.TokenGtEq:
		g.emit(vm.OpGte, 0, n.SrcPos)
	default:
		return fmt.Errorf("%w: %d", errUnexpectedBinaryOp, n.Op)
	}
	return nil
}

func (g *vmCodegen) VisitCallExpr(n *ast.CallExpr) error {
	for _, arg := range n.Args {
		err := arg.Accept(g)
		if err != nil {
			return err
		}
	}
	if !n.IsBuiltin {
		g.emit(vm.OpCall, int64(n.FuncIndex), n.SrcPos)
		return nil
	}

	switch n.Callee {
	case sema.NamePrintln:
		g.emit(vm.OpCallPrintln, 0, n.SrcPos)
	case sema.NameReadInt:
		g.emit(vm.OpCallReadInt, 0, n.SrcPos)
	case sema.NameReadFloat:
		g.emit(vm.OpCallReadFloat, 0, n.SrcPos)
	case sema.NameReadLine:
		g.emit(vm.OpCallReadLine, 0, n.SrcPos)
	case sema.NameAbs:
		g.emit(vm.OpCallAbs, 0, n.SrcPos)
	case sema.NameMin:
		g.emit(vm.OpCallMin, int64(len(n.Args)), n.SrcPos)
	case sema.NameMax:
		g.emit(vm.OpCallMax, int64(len(n.Args)), n.SrcPos)
	case sema.NameToFloat:
		g.emit(vm.OpCallToFloat, 0, n.SrcPos)
	case sema.NameToInt:
		g.emit(vm.OpCallToInt, 0, n.SrcPos)
	case sema.NameToString:
		g.emit(vm.OpCallToString, 0, n.SrcPos)
	case sema.NameLen:
		g.emit(vm.OpCallLen, 0, n.SrcPos)
	case sema.NameSubstr:
		g.emit(vm.OpCallSubstr, 0, n.SrcPos)
	case sema.NameAppend:
		g.emit(vm.OpCallAppend, 0, n.SrcPos)
	default:
		return fmt.Errorf("%w: %s", errUnexpectedBuiltin, n.Callee)
	}
	return nil
}
