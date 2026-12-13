package sema

import (
	"slices"
	"strings"

	"compiler/internal/ast"
	"compiler/internal/lex"
)

const (
	nameMain      = "main"
	nameInt       = "int"
	nameFloat     = "float"
	nameBool      = "bool"
	nameFmt       = "fmt"
	nameAbs       = "abs"
	nameMin       = "min"
	nameMax       = "max"
	nameToFloat   = "toFloat"
	nameToInt     = "toInt"
	namePrintln   = "fmt.Println"
	nameReadInt   = "fmt.ReadInt"
	nameReadFloat = "fmt.ReadFloat"
)

var reservedNames = map[string]bool{
	nameMain:    true,
	nameInt:     true,
	nameFloat:   true,
	nameBool:    true,
	nameFmt:     true,
	nameAbs:     true,
	nameMin:     true,
	nameMax:     true,
	nameToFloat: true,
	nameToInt:   true,
}

type varSym struct {
	slot    int
	valType ast.ValType
}

type funcSym struct {
	index      int
	paramTypes []ast.ValType
	retType    ast.ValType
}

type Result struct {
	NumGlobals int
	MainIndex  int
	FuncCount  int
}

type semaContext struct {
	globals map[string]varSym
	funcs   map[string]funcSym
	result  Result
}

var builtinNames = map[string]bool{
	namePrintln:   true,
	nameReadInt:   true,
	nameReadFloat: true,
	nameAbs:       true,
	nameMin:       true,
	nameMax:       true,
	nameToFloat:   true,
	nameToInt:     true,
}

func Analyze(prog *ast.Program) (*Result, error) {
	ctx := &semaContext{
		globals: make(map[string]varSym),
		funcs:   make(map[string]funcSym),
	}

	passes := []ast.Visitor{
		newDeclarationsPass(ctx),
		newNameResolutionPass(ctx),
		newTypeCheckPass(ctx),
		newControlFlowPass(),
	}

	for _, pass := range passes {
		if err := prog.Accept(pass); err != nil {
			return nil, err
		}
	}

	ctx.result.NumGlobals = len(ctx.globals)
	ctx.result.FuncCount = len(ctx.funcs)
	return &ctx.result, nil
}

type declarationsPass struct {
	AbstractPass
	ctx *semaContext
}

func newDeclarationsPass(ctx *semaContext) *declarationsPass {
	p := &declarationsPass{ctx: ctx}
	p.initSelf(p)
	return p
}

func (p *declarationsPass) VisitProgram(n *ast.Program) error {
	for _, decl := range n.Decls {
		switch d := decl.(type) {
		case *ast.VarDecl:
			if err := p.registerGlobalVar(d); err != nil {
				return err
			}
		case *ast.FuncDecl:
			if err := p.registerFuncDecl(d); err != nil {
				return err
			}
		}
	}

	mainSym, ok := p.ctx.funcs[nameMain]
	if !ok {
		return newSemanticError(n.SrcPos, "missing entry point function 'main'")
	}
	p.ctx.result.MainIndex = mainSym.index
	return nil
}

func (p *declarationsPass) registerGlobalVar(d *ast.VarDecl) error {
	if reservedNames[d.Name] {
		return newSemanticError(d.SrcPos, "cannot declare variable with reserved name %q", d.Name)
	}
	if _, exists := p.ctx.globals[d.Name]; exists {
		return newSemanticError(d.SrcPos, "global variable %q already declared", d.Name)
	}
	if _, exists := p.ctx.funcs[d.Name]; exists {
		return newSemanticError(d.SrcPos, "name %q conflicts with function", d.Name)
	}
	vt, _ := ast.ParseValType(d.Type)
	slot := len(p.ctx.globals)
	d.ValType = vt
	d.Slot = slot
	d.IsGlobal = true
	p.ctx.globals[d.Name] = varSym{slot: slot, valType: vt}
	return nil
}

func (p *declarationsPass) registerFuncDecl(d *ast.FuncDecl) error {
	if d.Name != nameMain && reservedNames[d.Name] {
		return newSemanticError(d.SrcPos, "cannot declare function with reserved name %q", d.Name)
	}
	if _, exists := p.ctx.funcs[d.Name]; exists {
		return newSemanticError(d.SrcPos, "function %q already declared", d.Name)
	}
	if _, exists := p.ctx.globals[d.Name]; exists {
		return newSemanticError(d.SrcPos, "name %q conflicts with global variable", d.Name)
	}

	retType := ast.TypeVoid
	if d.ReturnType != "" {
		retType, _ = ast.ParseValType(d.ReturnType)
	}
	if d.Name == nameMain && (len(d.Params) != 0 || retType != ast.TypeVoid) {
		return newSemanticError(d.SrcPos, "function 'main' must have no parameters and no return value")
	}

	paramTypes := make([]ast.ValType, len(d.Params))
	for i := range d.Params {
		pt, _ := ast.ParseValType(d.Params[i].Type)
		d.Params[i].ValType = pt
		paramTypes[i] = pt
	}

	idx := len(p.ctx.funcs)
	d.RetType = retType
	d.FuncIndex = idx
	p.ctx.funcs[d.Name] = funcSym{index: idx, paramTypes: paramTypes, retType: retType}
	return nil
}

type nameResolutionPass struct {
	AbstractPass
	ctx       *semaContext
	inFunc    bool
	scopes    []map[string]varSym
	nextLocal int
}

func newNameResolutionPass(ctx *semaContext) *nameResolutionPass {
	p := &nameResolutionPass{ctx: ctx}
	p.initSelf(p)
	return p
}

func (p *nameResolutionPass) pushScope() {
	p.scopes = append(p.scopes, make(map[string]varSym))
}

func (p *nameResolutionPass) popScope() {
	p.scopes = p.scopes[:len(p.scopes)-1]
}

func (p *nameResolutionPass) resolveVar(name string) (varSym, bool, bool) {
	for _, sc := range slices.Backward(p.scopes) {
		if sym, ok := sc[name]; ok {
			return sym, true, true
		}
	}
	if sym, ok := p.ctx.globals[name]; ok {
		return sym, false, true
	}
	return varSym{}, false, false
}

func (p *nameResolutionPass) VisitFuncDecl(n *ast.FuncDecl) error {
	p.inFunc = true
	p.scopes = nil
	p.nextLocal = 0
	defer func() { p.inFunc = false }()

	p.pushScope()
	defer p.popScope()

	root := p.scopes[0]
	for i := range n.Params {
		param := &n.Params[i]
		if reservedNames[param.Name] {
			return newSemanticError(param.SrcPos, "cannot declare parameter with reserved name %q", param.Name)
		}
		if _, exists := root[param.Name]; exists {
			return newSemanticError(param.SrcPos, "duplicate parameter %q", param.Name)
		}
		param.Slot = p.nextLocal
		root[param.Name] = varSym{slot: param.Slot, valType: param.ValType}
		p.nextLocal++
	}

	for _, stmt := range n.Body.Stmts {
		if err := p.visit(stmt); err != nil {
			return err
		}
	}
	n.NumLocals = p.nextLocal
	return nil
}

func (p *nameResolutionPass) VisitBlockStmt(n *ast.BlockStmt) error {
	p.pushScope()
	defer p.popScope()
	return p.AbstractPass.VisitBlockStmt(n)
}

func (p *nameResolutionPass) VisitForStmt(n *ast.ForStmt) error {
	p.pushScope()
	defer p.popScope()
	return p.AbstractPass.VisitForStmt(n)
}

func (p *nameResolutionPass) VisitVarDecl(n *ast.VarDecl) error {
	if !p.inFunc {
		return p.visit(n.Init)
	}
	if reservedNames[n.Name] {
		return newSemanticError(n.SrcPos, "cannot declare variable with reserved name %q", n.Name)
	}
	if err := p.visit(n.Init); err != nil {
		return err
	}
	cur := p.scopes[len(p.scopes)-1]
	if _, exists := cur[n.Name]; exists {
		return newSemanticError(n.SrcPos, "variable %q already declared in this scope", n.Name)
	}
	vt, _ := ast.ParseValType(n.Type)
	slot := p.nextLocal
	p.nextLocal++
	n.ValType = vt
	n.Slot = slot
	n.IsGlobal = false
	cur[n.Name] = varSym{slot: slot, valType: vt}
	return nil
}

func (p *nameResolutionPass) VisitAssignStmt(n *ast.AssignStmt) error {
	if err := p.visit(n.Value); err != nil {
		return err
	}
	sym, isLocal, ok := p.resolveVar(n.Name)
	if !ok {
		return newSemanticError(n.SrcPos, "undeclared variable %q", n.Name)
	}
	n.Slot = sym.slot
	n.IsGlobal = !isLocal
	n.ValType = sym.valType
	return nil
}

func (p *nameResolutionPass) VisitIdentExpr(n *ast.IdentExpr) error {
	sym, isLocal, ok := p.resolveVar(n.Name)
	if !ok {
		return newSemanticError(n.SrcPos, "undeclared variable %q", n.Name)
	}
	n.Slot = sym.slot
	n.IsGlobal = !isLocal
	n.ValType = sym.valType
	return nil
}

func (p *nameResolutionPass) VisitCallExpr(n *ast.CallExpr) error {
	if n.Callee == nameMain {
		return newSemanticError(n.SrcPos, "explicit call to 'main' is forbidden")
	}
	for _, arg := range n.Args {
		if err := p.visit(arg); err != nil {
			return err
		}
	}
	if builtinNames[n.Callee] {
		n.IsBuiltin = true
		return nil
	}
	if strings.Contains(n.Callee, ".") {
		return newSemanticError(n.SrcPos, "unknown qualified function %q", n.Callee)
	}
	if _, _, ok := p.resolveVar(n.Callee); ok {
		return newSemanticError(n.SrcPos, "cannot call non-function variable %q", n.Callee)
	}
	fn, ok := p.ctx.funcs[n.Callee]
	if !ok {
		return newSemanticError(n.SrcPos, "unknown function %q", n.Callee)
	}
	n.IsBuiltin = false
	n.FuncIndex = fn.index
	return nil
}

type typeCheckPass struct {
	AbstractPass
	ctx     *semaContext
	curFunc *ast.FuncDecl
}

func newTypeCheckPass(ctx *semaContext) *typeCheckPass {
	p := &typeCheckPass{ctx: ctx}
	p.initSelf(p)
	return p
}

func (p *typeCheckPass) VisitFuncDecl(n *ast.FuncDecl) error {
	p.curFunc = n
	defer func() { p.curFunc = nil }()
	return p.visit(n.Body)
}

func (p *typeCheckPass) VisitVarDecl(n *ast.VarDecl) error {
	if n.Init == nil {
		return nil
	}
	if err := p.visit(n.Init); err != nil {
		return err
	}
	if n.Init.ExprType() != n.ValType {
		return newSemanticError(n.SrcPos, "cannot initialize %s variable %q with %s", n.ValType, n.Name, n.Init.ExprType())
	}
	return nil
}

func (p *typeCheckPass) VisitAssignStmt(n *ast.AssignStmt) error {
	if err := p.visit(n.Value); err != nil {
		return err
	}
	if n.Value.ExprType() != n.ValType {
		return newSemanticError(n.SrcPos, "cannot assign %s to %s variable %q", n.Value.ExprType(), n.ValType, n.Name)
	}
	return nil
}

func (p *typeCheckPass) VisitIfStmt(n *ast.IfStmt) error {
	if err := p.visit(n.Cond); err != nil {
		return err
	}
	if n.Cond.ExprType() != ast.TypeBool {
		return newSemanticError(n.Cond.Pos(), "if condition must have type bool, got %s", n.Cond.ExprType())
	}
	if err := p.visit(n.Then); err != nil {
		return err
	}
	return p.visit(n.Else)
}

func (p *typeCheckPass) VisitForStmt(n *ast.ForStmt) error {
	if err := p.visit(n.Init); err != nil {
		return err
	}
	if n.Cond != nil {
		if err := p.visit(n.Cond); err != nil {
			return err
		}
		if n.Cond.ExprType() != ast.TypeBool {
			return newSemanticError(n.Cond.Pos(), "for condition must have type bool, got %s", n.Cond.ExprType())
		}
	}
	if err := p.visit(n.Post); err != nil {
		return err
	}
	return p.visit(n.Body)
}

func (p *typeCheckPass) VisitReturnStmt(n *ast.ReturnStmt) error {
	if p.curFunc.RetType == ast.TypeVoid {
		if n.Value != nil {
			return newSemanticError(n.SrcPos, "function %q does not return a value", p.curFunc.Name)
		}
		return nil
	}
	if n.Value == nil {
		return newSemanticError(n.SrcPos, "function %q must return a %s value", p.curFunc.Name, p.curFunc.RetType)
	}
	if err := p.visit(n.Value); err != nil {
		return err
	}
	if n.Value.ExprType() != p.curFunc.RetType {
		return newSemanticError(n.SrcPos, "cannot return %s from function %q expecting %s", n.Value.ExprType(), p.curFunc.Name, p.curFunc.RetType)
	}
	return nil
}

func (p *typeCheckPass) VisitExprStmt(n *ast.ExprStmt) error {
	if err := p.visit(n.Expr); err != nil {
		return err
	}
	if call, ok := n.Expr.(*ast.CallExpr); ok && call.Parenthesized && call.ValType == ast.TypeVoid {
		return newSemanticError(n.SrcPos, "void function call cannot be used inside parentheses")
	}
	return nil
}

func (p *typeCheckPass) VisitIntLiteral(n *ast.IntLiteral) error {
	n.ValType = ast.TypeInt
	return nil
}

func (p *typeCheckPass) VisitFloatLiteral(n *ast.FloatLiteral) error {
	n.ValType = ast.TypeFloat
	return nil
}

func (p *typeCheckPass) VisitBoolLiteral(n *ast.BoolLiteral) error {
	n.ValType = ast.TypeBool
	return nil
}

func (p *typeCheckPass) VisitUnaryExpr(n *ast.UnaryExpr) error {
	if err := p.visit(n.Operand); err != nil {
		return err
	}
	ot := n.Operand.ExprType()
	switch n.Op {
	case lex.TokenMinus:
		if !ot.IsNumeric() {
			return newSemanticError(n.SrcPos, "unary '-' requires numeric operand, got %s", ot)
		}
		n.ValType = ot
	case lex.TokenNot:
		if ot != ast.TypeBool {
			return newSemanticError(n.SrcPos, "unary '!' requires bool operand, got %s", ot)
		}
		n.ValType = ast.TypeBool
	default:
		return newSemanticError(n.SrcPos, "unsupported unary operator")
	}
	return nil
}

func (p *typeCheckPass) VisitBinaryExpr(n *ast.BinaryExpr) error {
	if err := p.visit(n.Left); err != nil {
		return err
	}
	if err := p.visit(n.Right); err != nil {
		return err
	}
	lt, rt := n.Left.ExprType(), n.Right.ExprType()

	switch n.Op {
	case lex.TokenPlus, lex.TokenMinus, lex.TokenStar, lex.TokenSlash:
		if !lt.IsNumeric() || lt != rt {
			return newSemanticError(n.SrcPos, "arithmetic operator requires matching numeric operands, got %s and %s", lt, rt)
		}
		n.ValType = lt

	case lex.TokenPercent:
		if lt != ast.TypeInt || rt != ast.TypeInt {
			return newSemanticError(n.SrcPos, "operator '%%' requires int operands, got %s and %s", lt, rt)
		}
		n.ValType = ast.TypeInt

	case lex.TokenLt, lex.TokenLtEq, lex.TokenGt, lex.TokenGtEq:
		if !lt.IsNumeric() || lt != rt {
			return newSemanticError(n.SrcPos, "comparison operator requires matching numeric operands, got %s and %s", lt, rt)
		}
		n.ValType = ast.TypeBool

	case lex.TokenEq, lex.TokenNotEq:
		if lt == ast.TypeVoid || lt != rt {
			return newSemanticError(n.SrcPos, "equality operator requires matching non-void operands, got %s and %s", lt, rt)
		}
		n.ValType = ast.TypeBool

	case lex.TokenAnd, lex.TokenOr:
		if lt != ast.TypeBool || rt != ast.TypeBool {
			return newSemanticError(n.SrcPos, "logical operator requires bool operands, got %s and %s", lt, rt)
		}
		n.ValType = ast.TypeBool

	default:
		return newSemanticError(n.SrcPos, "unsupported binary operator")
	}
	return nil
}

func (p *typeCheckPass) VisitCallExpr(n *ast.CallExpr) error {
	for _, arg := range n.Args {
		if err := p.visit(arg); err != nil {
			return err
		}
	}

	if n.IsBuiltin {
		return p.checkBuiltinCall(n)
	}

	fn := p.ctx.funcs[n.Callee]
	if len(n.Args) != len(fn.paramTypes) {
		return newSemanticError(n.SrcPos, "function %q expects %d argument(s), got %d", n.Callee, len(fn.paramTypes), len(n.Args))
	}
	for i, arg := range n.Args {
		if arg.ExprType() != fn.paramTypes[i] {
			return newSemanticError(arg.Pos(), "argument %d of %q expects %s, got %s", i+1, n.Callee, fn.paramTypes[i], arg.ExprType())
		}
	}
	n.ValType = fn.retType
	return nil
}

func (p *typeCheckPass) checkBuiltinCall(n *ast.CallExpr) error {
	switch n.Callee {
	case namePrintln:
		return p.checkPrintlnCall(n)
	case nameReadInt:
		return p.checkZeroArgBuiltin(n, ast.TypeInt)
	case nameReadFloat:
		return p.checkZeroArgBuiltin(n, ast.TypeFloat)
	case nameAbs:
		return p.checkAbsCall(n)
	case nameMin, nameMax:
		return p.checkMinMaxCall(n)
	case nameToFloat:
		return p.checkConvertCall(n, ast.TypeInt, ast.TypeFloat)
	case nameToInt:
		return p.checkConvertCall(n, ast.TypeFloat, ast.TypeInt)
	}
	return nil
}

func (p *typeCheckPass) checkZeroArgBuiltin(n *ast.CallExpr, ret ast.ValType) error {
	if len(n.Args) != 0 {
		return newSemanticError(n.SrcPos, "%s expects 0 arguments, got %d", n.Callee, len(n.Args))
	}
	n.ValType = ret
	return nil
}

func (p *typeCheckPass) checkPrintlnCall(n *ast.CallExpr) error {
	if len(n.Args) != 1 {
		return newSemanticError(n.SrcPos, "fmt.Println expects 1 argument, got %d", len(n.Args))
	}
	if n.Args[0].ExprType() == ast.TypeVoid {
		return newSemanticError(n.Args[0].Pos(), "fmt.Println cannot print void value")
	}
	n.ValType = ast.TypeVoid
	return nil
}

func (p *typeCheckPass) checkAbsCall(n *ast.CallExpr) error {
	if len(n.Args) != 1 {
		return newSemanticError(n.SrcPos, "abs expects 1 argument, got %d", len(n.Args))
	}
	t := n.Args[0].ExprType()
	if !t.IsNumeric() {
		return newSemanticError(n.Args[0].Pos(), "abs expects numeric argument, got %s", t)
	}
	n.ValType = t
	return nil
}

func (p *typeCheckPass) checkMinMaxCall(n *ast.CallExpr) error {
	if len(n.Args) < 1 {
		return newSemanticError(n.SrcPos, "%s expects at least 1 argument", n.Callee)
	}
	firstType := n.Args[0].ExprType()
	if !firstType.IsNumeric() {
		return newSemanticError(n.Args[0].Pos(), "%s expects numeric arguments, got %s", n.Callee, firstType)
	}
	for i := 1; i < len(n.Args); i++ {
		if n.Args[i].ExprType() != firstType {
			return newSemanticError(n.Args[i].Pos(), "%s arguments must all have type %s, got %s", n.Callee, firstType, n.Args[i].ExprType())
		}
	}
	n.ValType = firstType
	return nil
}

func (p *typeCheckPass) checkConvertCall(n *ast.CallExpr, expected, ret ast.ValType) error {
	if len(n.Args) != 1 {
		return newSemanticError(n.SrcPos, "%s expects 1 argument, got %d", n.Callee, len(n.Args))
	}
	if n.Args[0].ExprType() != expected {
		return newSemanticError(n.Args[0].Pos(), "%s expects %s argument, got %s", n.Callee, expected, n.Args[0].ExprType())
	}
	n.ValType = ret
	return nil
}

type controlFlowPass struct {
	AbstractPass
	loopDepth int
}

func newControlFlowPass() *controlFlowPass {
	p := &controlFlowPass{}
	p.initSelf(p)
	return p
}

func (p *controlFlowPass) VisitFuncDecl(n *ast.FuncDecl) error {
	p.loopDepth = 0
	if err := p.visit(n.Body); err != nil {
		return err
	}
	if n.RetType != ast.TypeVoid && !stmtAlwaysReturns(n.Body) {
		return newSemanticError(n.SrcPos, "function %q must return a value on all control paths", n.Name)
	}
	return nil
}

func (p *controlFlowPass) VisitForStmt(n *ast.ForStmt) error {
	if err := p.visit(n.Init); err != nil {
		return err
	}
	if err := p.visit(n.Cond); err != nil {
		return err
	}
	if err := p.visit(n.Post); err != nil {
		return err
	}
	p.loopDepth++
	err := p.visit(n.Body)
	p.loopDepth--
	return err
}

func (p *controlFlowPass) VisitBreakStmt(n *ast.BreakStmt) error {
	if p.loopDepth == 0 {
		return newSemanticError(n.SrcPos, "'break' statement outside of loop")
	}
	return nil
}

func (p *controlFlowPass) VisitContinueStmt(n *ast.ContinueStmt) error {
	if p.loopDepth == 0 {
		return newSemanticError(n.SrcPos, "'continue' statement outside of loop")
	}
	return nil
}

func stmtAlwaysReturns(stmt ast.Stmt) bool {
	switch s := stmt.(type) {
	case *ast.ReturnStmt:
		return true
	case *ast.BlockStmt:
		for _, child := range s.Stmts {
			if stmtAlwaysReturns(child) {
				return true
			}
		}
		return false
	case *ast.IfStmt:
		return s.Else != nil && stmtAlwaysReturns(s.Then) && stmtAlwaysReturns(s.Else)
	default:
		return false
	}
}
