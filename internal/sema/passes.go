package sema

import (
	"slices"
	"strings"

	"compiler/internal/ast"
	"compiler/internal/lex"
)

const (
	NameMain      = "main"
	NameInt       = "int"
	NameFloat     = "float"
	NameBool      = "bool"
	NameString    = "string"
	NameFmt       = "fmt"
	NameAbs       = "abs"
	NameMin       = "min"
	NameMax       = "max"
	NameToFloat   = "toFloat"
	NameToInt     = "toInt"
	NameToString  = "toString"
	NameLen       = "len"
	NameSubstr    = "substr"
	NameMake      = "make"
	NameAppend    = "append"
	NamePrintln   = "fmt.Println"
	NameReadInt   = "fmt.ReadInt"
	NameReadFloat = "fmt.ReadFloat"
	NameReadLine  = "fmt.ReadLine"
)

var reservedNames = map[string]bool{
	NameMain:     true,
	NameInt:      true,
	NameFloat:    true,
	NameBool:     true,
	NameString:   true,
	NameFmt:      true,
	NameAbs:      true,
	NameMin:      true,
	NameMax:      true,
	NameToFloat:  true,
	NameToInt:    true,
	NameToString: true,
	NameLen:      true,
	NameSubstr:   true,
	NameMake:     true,
	NameAppend:   true,
}

type varSym struct {
	slot    int
	valType *ast.Type
}

type funcSym struct {
	index      int
	paramTypes []*ast.Type
	retType    *ast.Type
}

type Result struct {
	NumGlobals int
	MainIndex  int
	FuncCount  int
}

type semaContext struct {
	globals   map[string]varSym
	funcs     map[string]funcSym
	typeDecls map[string]*ast.TypeDecl
	types     map[string]*ast.Type
	result    Result
}

func (c *semaContext) resolveType(ref *ast.TypeRef) (*ast.Type, error) {
	if ref == nil {
		return ast.VoidType, nil
	}
	if ref.Elem != nil {
		elem, err := c.resolveType(ref.Elem)
		if err != nil {
			return nil, err
		}
		return ast.ArrayOf(elem), nil
	}
	if pt, ok := ast.ParsePrimitiveType(ref.Name); ok {
		return pt, nil
	}
	if t, ok := c.types[ref.Name]; ok {
		return t, nil
	}
	return nil, newSemanticError(ref.SrcPos, "unknown type %q", ref.Name)
}

var builtinNames = map[string]bool{
	NamePrintln:   true,
	NameReadInt:   true,
	NameReadFloat: true,
	NameReadLine:  true,
	NameAbs:       true,
	NameMin:       true,
	NameMax:       true,
	NameToFloat:   true,
	NameToInt:     true,
	NameToString:  true,
	NameLen:       true,
	NameSubstr:    true,
	NameAppend:    true,
}

func Analyze(prog *ast.Program) (*Result, error) {
	ctx := &semaContext{
		globals:   make(map[string]varSym),
		funcs:     make(map[string]funcSym),
		typeDecls: make(map[string]*ast.TypeDecl),
		types:     make(map[string]*ast.Type),
	}

	passes := []ast.Visitor{
		newDeclarationsPass(ctx),
		newNameResolutionPass(ctx),
		newTypeCheckPass(ctx),
		newControlFlowPass(),
	}

	for _, pass := range passes {
		err := prog.Accept(pass)
		if err != nil {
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
		if td, ok := decl.(*ast.TypeDecl); ok {
			err := p.registerTypeDecl(td)
			if err != nil {
				return err
			}
		}
	}

	visiting := make(map[string]bool)
	for _, decl := range n.Decls {
		if td, ok := decl.(*ast.TypeDecl); ok {
			_, err := p.resolveNamedType(td.Name, td.SrcPos, visiting)
			if err != nil {
				return err
			}
		}
	}

	for _, decl := range n.Decls {
		switch d := decl.(type) {
		case *ast.VarDecl:
			err := p.registerGlobalVar(d)
			if err != nil {
				return err
			}
		case *ast.FuncDecl:
			err := p.registerFuncDecl(d)
			if err != nil {
				return err
			}
		}
	}

	mainSym, ok := p.ctx.funcs[NameMain]
	if !ok {
		return newSemanticError(n.SrcPos, "missing entry point function 'main'")
	}
	p.ctx.result.MainIndex = mainSym.index
	return nil
}

func (p *declarationsPass) registerTypeDecl(d *ast.TypeDecl) error {
	if reservedNames[d.Name] {
		return newSemanticError(d.SrcPos, "cannot declare type with reserved name %q", d.Name)
	}
	if _, exists := p.ctx.typeDecls[d.Name]; exists {
		return newSemanticError(d.SrcPos, "type %q already declared", d.Name)
	}
	p.ctx.typeDecls[d.Name] = d
	return nil
}

func (p *declarationsPass) resolveTypeRefDFS(ref *ast.TypeRef, visiting map[string]bool) (*ast.Type, error) {
	if ref == nil {
		return ast.VoidType, nil
	}
	if ref.Elem != nil {
		elem, err := p.resolveTypeRefDFS(ref.Elem, visiting)
		if err != nil {
			return nil, err
		}
		return ast.ArrayOf(elem), nil
	}
	if pt, ok := ast.ParsePrimitiveType(ref.Name); ok {
		return pt, nil
	}
	return p.resolveNamedType(ref.Name, ref.SrcPos, visiting)
}

func (p *declarationsPass) resolveNamedType(name string, pos lex.SrcPos, visiting map[string]bool) (*ast.Type, error) {
	if t, ok := p.ctx.types[name]; ok {
		return t, nil
	}
	td, ok := p.ctx.typeDecls[name]
	if !ok {
		return nil, newSemanticError(pos, "unknown type %q", name)
	}
	if visiting[name] {
		return nil, newSemanticError(td.SrcPos, "cyclic type definition involving %q", name)
	}
	visiting[name] = true
	resolved, err := p.resolveTypeRefDFS(td.Type, visiting)
	delete(visiting, name)
	if err != nil {
		return nil, err
	}
	p.ctx.types[name] = resolved
	return resolved, nil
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
	if _, exists := p.ctx.typeDecls[d.Name]; exists {
		return newSemanticError(d.SrcPos, "name %q conflicts with type", d.Name)
	}
	vt, err := p.ctx.resolveType(d.Type)
	if err != nil {
		return err
	}
	slot := len(p.ctx.globals)
	d.ValType = vt
	d.Slot = slot
	d.IsGlobal = true
	p.ctx.globals[d.Name] = varSym{slot: slot, valType: vt}
	return nil
}

func (p *declarationsPass) registerFuncDecl(d *ast.FuncDecl) error {
	if d.Name != NameMain && reservedNames[d.Name] {
		return newSemanticError(d.SrcPos, "cannot declare function with reserved name %q", d.Name)
	}
	if _, exists := p.ctx.funcs[d.Name]; exists {
		return newSemanticError(d.SrcPos, "function %q already declared", d.Name)
	}
	if _, exists := p.ctx.globals[d.Name]; exists {
		return newSemanticError(d.SrcPos, "name %q conflicts with global variable", d.Name)
	}
	if _, exists := p.ctx.typeDecls[d.Name]; exists {
		return newSemanticError(d.SrcPos, "name %q conflicts with type", d.Name)
	}

	retType := ast.VoidType
	if d.ReturnType != nil {
		var err error
		retType, err = p.ctx.resolveType(d.ReturnType)
		if err != nil {
			return err
		}
	}
	if d.Name == NameMain && (len(d.Params) != 0 || !retType.IsVoid()) {
		return newSemanticError(d.SrcPos, "function 'main' must have no parameters and no return value")
	}

	paramTypes := make([]*ast.Type, len(d.Params))
	for i := range d.Params {
		pt, err := p.ctx.resolveType(d.Params[i].Type)
		if err != nil {
			return err
		}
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
		if _, exists := p.ctx.typeDecls[param.Name]; exists {
			return newSemanticError(param.SrcPos, "parameter name %q conflicts with type", param.Name)
		}
		if _, exists := root[param.Name]; exists {
			return newSemanticError(param.SrcPos, "duplicate parameter %q", param.Name)
		}
		param.Slot = p.nextLocal
		root[param.Name] = varSym{slot: param.Slot, valType: param.ValType}
		p.nextLocal++
	}

	for _, stmt := range n.Body.Stmts {
		err := p.visit(stmt)
		if err != nil {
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
	if _, exists := p.ctx.typeDecls[n.Name]; exists {
		return newSemanticError(n.SrcPos, "variable name %q conflicts with type", n.Name)
	}
	err := p.visit(n.Init)
	if err != nil {
		return err
	}
	cur := p.scopes[len(p.scopes)-1]
	if _, exists := cur[n.Name]; exists {
		return newSemanticError(n.SrcPos, "variable %q already declared in this scope", n.Name)
	}
	vt, err := p.ctx.resolveType(n.Type)
	if err != nil {
		return err
	}
	slot := p.nextLocal
	p.nextLocal++
	n.ValType = vt
	n.Slot = slot
	n.IsGlobal = false
	cur[n.Name] = varSym{slot: slot, valType: vt}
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
	if n.Callee == NameMain {
		return newSemanticError(n.SrcPos, "explicit call to 'main' is forbidden")
	}
	for _, arg := range n.Args {
		err := p.visit(arg)
		if err != nil {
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
	err := p.visit(n.Init)
	if err != nil {
		return err
	}
	if !n.Init.ExprType().Equal(n.ValType) {
		return newSemanticError(n.SrcPos, "cannot initialize %s variable %q with %s", n.ValType, n.Name, n.Init.ExprType())
	}
	return nil
}

func (p *typeCheckPass) VisitAssignStmt(n *ast.AssignStmt) error {
	err := p.visit(n.Target)
	if err != nil {
		return err
	}
	err = p.visit(n.Value)
	if err != nil {
		return err
	}
	if !n.Value.ExprType().Equal(n.Target.ExprType()) {
		if id, ok := n.Target.(*ast.IdentExpr); ok {
			return newSemanticError(n.SrcPos, "cannot assign %s to %s variable %q", n.Value.ExprType(), id.ValType, id.Name)
		}
		return newSemanticError(n.SrcPos, "cannot assign %s to %s element", n.Value.ExprType(), n.Target.ExprType())
	}
	return nil
}

func (p *typeCheckPass) VisitIfStmt(n *ast.IfStmt) error {
	err := p.visit(n.Cond)
	if err != nil {
		return err
	}
	if n.Cond.ExprType().Kind != ast.TypeBool {
		return newSemanticError(n.Cond.Pos(), "if condition must have type bool, got %s", n.Cond.ExprType())
	}
	err = p.visit(n.Then)
	if err != nil {
		return err
	}
	return p.visit(n.Else)
}

func (p *typeCheckPass) VisitForStmt(n *ast.ForStmt) error {
	err := p.visit(n.Init)
	if err != nil {
		return err
	}
	if n.Cond != nil {
		err := p.visit(n.Cond)
		if err != nil {
			return err
		}
		if n.Cond.ExprType().Kind != ast.TypeBool {
			return newSemanticError(n.Cond.Pos(), "for condition must have type bool, got %s", n.Cond.ExprType())
		}
	}
	err = p.visit(n.Post)
	if err != nil {
		return err
	}
	return p.visit(n.Body)
}

func (p *typeCheckPass) VisitReturnStmt(n *ast.ReturnStmt) error {
	if p.curFunc.RetType.IsVoid() {
		if n.Value != nil {
			return newSemanticError(n.SrcPos, "function %q does not return a value", p.curFunc.Name)
		}
		return nil
	}
	if n.Value == nil {
		return newSemanticError(n.SrcPos, "function %q must return a %s value", p.curFunc.Name, p.curFunc.RetType)
	}
	err := p.visit(n.Value)
	if err != nil {
		return err
	}
	if !n.Value.ExprType().Equal(p.curFunc.RetType) {
		return newSemanticError(n.SrcPos, "cannot return %s from function %q expecting %s", n.Value.ExprType(), p.curFunc.Name, p.curFunc.RetType)
	}
	return nil
}

func (p *typeCheckPass) VisitIntLiteral(n *ast.IntLiteral) error {
	n.ValType = ast.IntType
	return nil
}

func (p *typeCheckPass) VisitFloatLiteral(n *ast.FloatLiteral) error {
	n.ValType = ast.FloatType
	return nil
}

func (p *typeCheckPass) VisitBoolLiteral(n *ast.BoolLiteral) error {
	n.ValType = ast.BoolType
	return nil
}

func (p *typeCheckPass) VisitStringLiteral(n *ast.StringLiteral) error {
	n.ValType = ast.StringType
	return nil
}

func (p *typeCheckPass) VisitArrayLiteral(n *ast.ArrayLiteral) error {
	t, err := p.ctx.resolveType(n.Type)
	if err != nil {
		return err
	}
	if t.Kind != ast.TypeArray {
		return newSemanticError(n.SrcPos, "array literal requires array type, got %s", t)
	}
	for _, el := range n.Elements {
		err := p.visit(el)
		if err != nil {
			return err
		}
		if !el.ExprType().Equal(t.Elem) {
			return newSemanticError(el.Pos(), "array element expects %s, got %s", t.Elem, el.ExprType())
		}
	}
	n.ValType = t
	return nil
}

func (p *typeCheckPass) VisitMakeExpr(n *ast.MakeExpr) error {
	t, err := p.ctx.resolveType(n.Type)
	if err != nil {
		return err
	}
	if t.Kind != ast.TypeArray {
		return newSemanticError(n.SrcPos, "make requires array type, got %s", t)
	}
	err = p.visit(n.Len)
	if err != nil {
		return err
	}
	if n.Len.ExprType().Kind != ast.TypeInt {
		return newSemanticError(n.Len.Pos(), "make length must have type int, got %s", n.Len.ExprType())
	}
	n.ValType = t
	return nil
}

func (p *typeCheckPass) VisitIndexExpr(n *ast.IndexExpr) error {
	err := p.visit(n.Target)
	if err != nil {
		return err
	}
	err = p.visit(n.Index)
	if err != nil {
		return err
	}
	tt := n.Target.ExprType()
	if tt.Kind != ast.TypeArray {
		return newSemanticError(n.SrcPos, "cannot index non-array type %s", tt)
	}
	if n.Index.ExprType().Kind != ast.TypeInt {
		return newSemanticError(n.Index.Pos(), "array index must have type int, got %s", n.Index.ExprType())
	}
	n.ValType = tt.Elem
	return nil
}

func (p *typeCheckPass) VisitUnaryExpr(n *ast.UnaryExpr) error {
	err := p.visit(n.Operand)
	if err != nil {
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
		if ot.Kind != ast.TypeBool {
			return newSemanticError(n.SrcPos, "unary '!' requires bool operand, got %s", ot)
		}
		n.ValType = ast.BoolType
	default:
		return newSemanticError(n.SrcPos, "unsupported unary operator")
	}
	return nil
}

func (p *typeCheckPass) VisitBinaryExpr(n *ast.BinaryExpr) error {
	err := p.visit(n.Left)
	if err != nil {
		return err
	}
	err = p.visit(n.Right)
	if err != nil {
		return err
	}
	lt, rt := n.Left.ExprType(), n.Right.ExprType()

	switch n.Op {
	case lex.TokenPlus:
		if lt.Kind == ast.TypeString && rt.Kind == ast.TypeString {
			n.ValType = ast.StringType
			return nil
		}
		if !lt.IsNumeric() || !lt.Equal(rt) {
			return newSemanticError(n.SrcPos, "arithmetic operator requires matching numeric operands, got %s and %s", lt, rt)
		}
		n.ValType = lt

	case lex.TokenMinus, lex.TokenStar, lex.TokenSlash:
		if !lt.IsNumeric() || !lt.Equal(rt) {
			return newSemanticError(n.SrcPos, "arithmetic operator requires matching numeric operands, got %s and %s", lt, rt)
		}
		n.ValType = lt

	case lex.TokenPercent:
		if lt.Kind != ast.TypeInt || rt.Kind != ast.TypeInt {
			return newSemanticError(n.SrcPos, "operator '%%' requires int operands, got %s and %s", lt, rt)
		}
		n.ValType = ast.IntType

	case lex.TokenLt, lex.TokenLtEq, lex.TokenGt, lex.TokenGtEq:
		if (lt.IsNumeric() || lt.Kind == ast.TypeString) && lt.Equal(rt) {
			n.ValType = ast.BoolType
			return nil
		}
		return newSemanticError(n.SrcPos, "comparison operator requires matching numeric operands or strings, got %s and %s", lt, rt)

	case lex.TokenEq, lex.TokenNotEq:
		if lt.Kind == ast.TypeArray || rt.Kind == ast.TypeArray {
			return newSemanticError(n.SrcPos, "equality operator is not supported for array operands, got %s and %s", lt, rt)
		}
		if lt.IsVoid() || !lt.Equal(rt) {
			return newSemanticError(n.SrcPos, "equality operator requires matching non-void operands, got %s and %s", lt, rt)
		}
		n.ValType = ast.BoolType

	case lex.TokenAnd, lex.TokenOr:
		if lt.Kind != ast.TypeBool || rt.Kind != ast.TypeBool {
			return newSemanticError(n.SrcPos, "logical operator requires bool operands, got %s and %s", lt, rt)
		}
		n.ValType = ast.BoolType

	default:
		return newSemanticError(n.SrcPos, "unsupported binary operator")
	}
	return nil
}

func (p *typeCheckPass) VisitCallExpr(n *ast.CallExpr) error {
	for _, arg := range n.Args {
		err := p.visit(arg)
		if err != nil {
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
		if !arg.ExprType().Equal(fn.paramTypes[i]) {
			return newSemanticError(arg.Pos(), "argument %d of %q expects %s, got %s", i+1, n.Callee, fn.paramTypes[i], arg.ExprType())
		}
	}
	n.ValType = fn.retType
	return nil
}

func (p *typeCheckPass) checkBuiltinCall(n *ast.CallExpr) error {
	switch n.Callee {
	case NamePrintln:
		return p.checkPrintlnCall(n)
	case NameReadInt:
		return p.checkZeroArgBuiltin(n, ast.IntType)
	case NameReadFloat:
		return p.checkZeroArgBuiltin(n, ast.FloatType)
	case NameReadLine:
		return p.checkZeroArgBuiltin(n, ast.StringType)
	case NameAbs:
		return p.checkAbsCall(n)
	case NameMin, NameMax:
		return p.checkMinMaxCall(n)
	case NameToFloat:
		return p.checkToFloatCall(n)
	case NameToInt:
		return p.checkToIntCall(n)
	case NameToString:
		return p.checkToStringCall(n)
	case NameLen:
		return p.checkLenCall(n)
	case NameSubstr:
		return p.checkSubstrCall(n)
	case NameAppend:
		return p.checkAppendCall(n)
	}
	return nil
}

func (p *typeCheckPass) checkZeroArgBuiltin(n *ast.CallExpr, ret *ast.Type) error {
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
	if n.Args[0].ExprType().IsVoid() {
		return newSemanticError(n.Args[0].Pos(), "fmt.Println cannot print void value")
	}
	n.ValType = ast.VoidType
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
		if !n.Args[i].ExprType().Equal(firstType) {
			return newSemanticError(n.Args[i].Pos(), "%s arguments must all have type %s, got %s", n.Callee, firstType, n.Args[i].ExprType())
		}
	}
	n.ValType = firstType
	return nil
}

func (p *typeCheckPass) checkToFloatCall(n *ast.CallExpr) error {
	if len(n.Args) != 1 {
		return newSemanticError(n.SrcPos, "toFloat expects 1 argument, got %d", len(n.Args))
	}
	t := n.Args[0].ExprType()
	if t.Kind != ast.TypeInt && t.Kind != ast.TypeString {
		return newSemanticError(n.Args[0].Pos(), "toFloat expects int or string argument, got %s", t)
	}
	n.ValType = ast.FloatType
	return nil
}

func (p *typeCheckPass) checkToIntCall(n *ast.CallExpr) error {
	if len(n.Args) != 1 {
		return newSemanticError(n.SrcPos, "toInt expects 1 argument, got %d", len(n.Args))
	}
	t := n.Args[0].ExprType()
	if t.Kind != ast.TypeFloat && t.Kind != ast.TypeString {
		return newSemanticError(n.Args[0].Pos(), "toInt expects float or string argument, got %s", t)
	}
	n.ValType = ast.IntType
	return nil
}

func (p *typeCheckPass) checkToStringCall(n *ast.CallExpr) error {
	if len(n.Args) != 1 {
		return newSemanticError(n.SrcPos, "toString expects 1 argument, got %d", len(n.Args))
	}
	t := n.Args[0].ExprType()
	if t.Kind != ast.TypeInt && t.Kind != ast.TypeFloat && t.Kind != ast.TypeBool {
		return newSemanticError(n.Args[0].Pos(), "toString expects int, float, or bool argument, got %s", t)
	}
	n.ValType = ast.StringType
	return nil
}

func (p *typeCheckPass) checkLenCall(n *ast.CallExpr) error {
	if len(n.Args) != 1 {
		return newSemanticError(n.SrcPos, "len expects 1 argument, got %d", len(n.Args))
	}
	t := n.Args[0].ExprType()
	if t.Kind != ast.TypeString && t.Kind != ast.TypeArray {
		return newSemanticError(n.Args[0].Pos(), "len expects string or array argument, got %s", t)
	}
	n.ValType = ast.IntType
	return nil
}

func (p *typeCheckPass) checkSubstrCall(n *ast.CallExpr) error {
	if len(n.Args) != 3 {
		return newSemanticError(n.SrcPos, "substr expects 3 arguments, got %d", len(n.Args))
	}
	if n.Args[0].ExprType().Kind != ast.TypeString {
		return newSemanticError(n.Args[0].Pos(), "argument 1 of substr expects string, got %s", n.Args[0].ExprType())
	}
	if n.Args[1].ExprType().Kind != ast.TypeInt {
		return newSemanticError(n.Args[1].Pos(), "argument 2 of substr expects int, got %s", n.Args[1].ExprType())
	}
	if n.Args[2].ExprType().Kind != ast.TypeInt {
		return newSemanticError(n.Args[2].Pos(), "argument 3 of substr expects int, got %s", n.Args[2].ExprType())
	}
	n.ValType = ast.StringType
	return nil
}

func (p *typeCheckPass) checkAppendCall(n *ast.CallExpr) error {
	if len(n.Args) != 2 {
		return newSemanticError(n.SrcPos, "append expects 2 arguments, got %d", len(n.Args))
	}
	arrType := n.Args[0].ExprType()
	if arrType.Kind != ast.TypeArray {
		return newSemanticError(n.Args[0].Pos(), "argument 1 of append expects array, got %s", arrType)
	}
	elemType := n.Args[1].ExprType()
	if !elemType.Equal(arrType.Elem) {
		return newSemanticError(n.Args[1].Pos(), "argument 2 of append expects %s, got %s", arrType.Elem, elemType)
	}
	n.ValType = arrType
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
	err := p.visit(n.Body)
	if err != nil {
		return err
	}
	if !n.RetType.IsVoid() && !stmtAlwaysReturns(n.Body) {
		return newSemanticError(n.SrcPos, "function %q must return a value on all control paths", n.Name)
	}
	return nil
}

func (p *controlFlowPass) VisitForStmt(n *ast.ForStmt) error {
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
	p.loopDepth++
	err = p.visit(n.Body)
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
