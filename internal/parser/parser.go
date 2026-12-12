package parser

import (
	"fmt"
	"math"
	"strconv"

	"compiler/internal/ast"
	"compiler/internal/lex"
)

type Parser struct {
	lexer        *lex.Lexer
	curr         lex.Token
	peek         lex.Token
	inGlobalInit bool
}

func New(lexer *lex.Lexer) (*Parser, error) {
	p := &Parser{lexer: lexer}
	tok, err := p.lexer.NextToken()
	if err != nil {
		return nil, err
	}
	p.curr = tok
	if p.curr.Type != lex.TokenEOF {
		next, err := p.lexer.NextToken()
		if err != nil {
			return nil, err
		}
		p.peek = next
	} else {
		p.peek = p.curr
	}
	return p, nil
}

func (p *Parser) advance() error {
	p.curr = p.peek
	if p.curr.Type == lex.TokenEOF {
		return nil
	}
	next, err := p.lexer.NextToken()
	if err != nil {
		return err
	}
	p.peek = next
	return nil
}

func (p *Parser) expect(tt lex.TokenType) (lex.Token, error) {
	if p.curr.Type != tt {
		return lex.Token{}, p.syntaxError(p.curr.Pos, "expected %s, got %s", tokenTypeName(tt), formatToken(p.curr))
	}
	tok := p.curr
	if err := p.advance(); err != nil {
		return lex.Token{}, err
	}
	return tok, nil
}

func (p *Parser) syntaxError(pos lex.SrcPos, format string, args ...any) error {
	return lex.NewParseError(pos, fmt.Sprintf(format, args...))
}

// program = { top_level_decl } , ? конец файла ? ;
func (p *Parser) ParseProgram() (*ast.Program, error) {
	startPos := p.curr.Pos
	var decls []ast.Decl
	for p.curr.Type != lex.TokenEOF {
		decl, err := p.parseTopLevelDecl()
		if err != nil {
			return nil, err
		}
		decls = append(decls, decl)
	}
	if _, err := p.expect(lex.TokenEOF); err != nil {
		return nil, err
	}
	return &ast.Program{Decls: decls, SrcPos: startPos}, nil
}

// top_level_decl = global_var_decl | func_decl ;
func (p *Parser) parseTopLevelDecl() (ast.Decl, error) {
	switch p.curr.Type {
	case lex.TokenKwVar:
		return p.parseGlobalVarDecl()
	case lex.TokenKwFunc:
		return p.parseFuncDecl()
	default:
		return nil, p.syntaxError(p.curr.Pos, "expected 'var' or 'func', got %s", formatToken(p.curr))
	}
}

// global_var_decl = "var" , identifier , type , [ "=" , expression ] , ";" ;
func (p *Parser) parseGlobalVarDecl() (*ast.VarDecl, error) {
	varTok, err := p.expect(lex.TokenKwVar)
	if err != nil {
		return nil, err
	}
	nameTok, err := p.expect(lex.TokenIdent)
	if err != nil {
		return nil, err
	}
	typeName, err := p.parseType()
	if err != nil {
		return nil, err
	}
	var initExpr ast.Expr
	if p.curr.Type == lex.TokenAssign {
		if err := p.advance(); err != nil {
			return nil, err
		}
		p.inGlobalInit = true
		initExpr, err = p.parseExpression()
		p.inGlobalInit = false
		if err != nil {
			return nil, err
		}
	}
	if _, err := p.expect(lex.TokenSemicolon); err != nil {
		return nil, err
	}
	return &ast.VarDecl{
		Name:   nameTok.Lexeme,
		Type:   typeName,
		Init:   initExpr,
		SrcPos: varTok.Pos,
	}, nil
}

// func_decl = "func" , identifier , "(" , [ param_list ] , ")" , [ type ] , block ;
func (p *Parser) parseFuncDecl() (*ast.FuncDecl, error) {
	funcTok, err := p.expect(lex.TokenKwFunc)
	if err != nil {
		return nil, err
	}
	nameTok, err := p.expect(lex.TokenIdent)
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(lex.TokenLParen); err != nil {
		return nil, err
	}
	var params []ast.Param
	if p.curr.Type != lex.TokenRParen {
		params, err = p.parseParamList()
		if err != nil {
			return nil, err
		}
	}
	if _, err := p.expect(lex.TokenRParen); err != nil {
		return nil, err
	}
	retType := ""
	if p.curr.Type != lex.TokenLBrace {
		retType, err = p.parseType()
		if err != nil {
			return nil, err
		}
	}
	body, err := p.parseBlock()
	if err != nil {
		return nil, err
	}
	return &ast.FuncDecl{
		Name:       nameTok.Lexeme,
		Params:     params,
		ReturnType: retType,
		Body:       body,
		SrcPos:     funcTok.Pos,
	}, nil
}

// param_list = param , { "," , param } ;
func (p *Parser) parseParamList() ([]ast.Param, error) {
	first, err := p.parseParam()
	if err != nil {
		return nil, err
	}
	params := []ast.Param{first}
	for p.curr.Type == lex.TokenComma {
		if err := p.advance(); err != nil {
			return nil, err
		}
		param, err := p.parseParam()
		if err != nil {
			return nil, err
		}
		params = append(params, param)
	}
	return params, nil
}

// param = identifier , type ;
func (p *Parser) parseParam() (ast.Param, error) {
	nameTok, err := p.expect(lex.TokenIdent)
	if err != nil {
		return ast.Param{}, err
	}
	typeName, err := p.parseType()
	if err != nil {
		return ast.Param{}, err
	}
	return ast.Param{Name: nameTok.Lexeme, Type: typeName, SrcPos: nameTok.Pos}, nil
}

// type = "int" | "float" | "bool" ;
func (p *Parser) parseType() (string, error) {
	tok, err := p.expect(lex.TokenIdent)
	if err != nil {
		return "", err
	}
	if _, ok := ast.ParseValType(tok.Lexeme); !ok {
		return "", p.syntaxError(tok.Pos, "expected type 'int', 'float', or 'bool', got %q", tok.Lexeme)
	}
	return tok.Lexeme, nil
}

// block = "{" , { statement } , "}" ;
func (p *Parser) parseBlock() (*ast.BlockStmt, error) {
	lbraceTok, err := p.expect(lex.TokenLBrace)
	if err != nil {
		return nil, err
	}
	var stmts []ast.Stmt
	for p.curr.Type != lex.TokenRBrace && p.curr.Type != lex.TokenEOF {
		stmt, err := p.parseStatement()
		if err != nil {
			return nil, err
		}
		stmts = append(stmts, stmt)
	}
	if _, err := p.expect(lex.TokenRBrace); err != nil {
		return nil, err
	}
	return &ast.BlockStmt{Stmts: stmts, SrcPos: lbraceTok.Pos}, nil
}

// statement = local_var_decl | if_statement | for_statement | break_statement | continue_statement | return_statement | block | assignment_statement | expression_statement ;
func (p *Parser) parseStatement() (ast.Stmt, error) {
	switch p.curr.Type {
	case lex.TokenKwVar:
		return p.parseLocalVarDecl()
	case lex.TokenKwIf:
		return p.parseIfStatement()
	case lex.TokenKwFor:
		return p.parseForStatement()
	case lex.TokenKwBreak:
		return p.parseBreakStatement()
	case lex.TokenKwContinue:
		return p.parseContinueStatement()
	case lex.TokenKwReturn:
		return p.parseReturnStatement()
	case lex.TokenLBrace:
		return p.parseBlock()
	case lex.TokenIdent:
		if p.peek.Type == lex.TokenAssign {
			return p.parseAssignmentStatement()
		}
	}
	return p.parseExpressionStatement()
}

// local_var_decl = local_var_init , ";" ;
func (p *Parser) parseLocalVarDecl() (*ast.VarDecl, error) {
	decl, err := p.parseLocalVarInit()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(lex.TokenSemicolon); err != nil {
		return nil, err
	}
	return decl, nil
}

// local_var_init = "var" , identifier , type , [ "=" , expression ] ;
func (p *Parser) parseLocalVarInit() (*ast.VarDecl, error) {
	varTok, err := p.expect(lex.TokenKwVar)
	if err != nil {
		return nil, err
	}
	nameTok, err := p.expect(lex.TokenIdent)
	if err != nil {
		return nil, err
	}
	typeName, err := p.parseType()
	if err != nil {
		return nil, err
	}
	var initExpr ast.Expr
	if p.curr.Type == lex.TokenAssign {
		if err := p.advance(); err != nil {
			return nil, err
		}
		initExpr, err = p.parseExpression()
		if err != nil {
			return nil, err
		}
	}
	return &ast.VarDecl{
		Name:   nameTok.Lexeme,
		Type:   typeName,
		Init:   initExpr,
		SrcPos: varTok.Pos,
	}, nil
}

// if_statement = "if" , expression , block , [ "else" , ( if_statement | block ) ] ;
func (p *Parser) parseIfStatement() (*ast.IfStmt, error) {
	ifTok, err := p.expect(lex.TokenKwIf)
	if err != nil {
		return nil, err
	}
	cond, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	thenBlock, err := p.parseBlock()
	if err != nil {
		return nil, err
	}
	var elseBranch ast.Stmt
	if p.curr.Type == lex.TokenKwElse {
		if err := p.advance(); err != nil {
			return nil, err
		}
		if p.curr.Type == lex.TokenKwIf {
			elseBranch, err = p.parseIfStatement()
		} else {
			elseBranch, err = p.parseBlock()
		}
		if err != nil {
			return nil, err
		}
	}
	return &ast.IfStmt{Cond: cond, Then: thenBlock, Else: elseBranch, SrcPos: ifTok.Pos}, nil
}

// for_statement = "for" , [ for_clause ] , block ;
func (p *Parser) parseForStatement() (*ast.ForStmt, error) {
	forTok, err := p.expect(lex.TokenKwFor)
	if err != nil {
		return nil, err
	}
	var initStmt ast.Stmt
	var cond ast.Expr
	var postStmt ast.Stmt
	if p.curr.Type != lex.TokenLBrace {
		initStmt, cond, postStmt, err = p.parseForClause()
		if err != nil {
			return nil, err
		}
	}
	body, err := p.parseBlock()
	if err != nil {
		return nil, err
	}
	return &ast.ForStmt{
		Init:   initStmt,
		Cond:   cond,
		Post:   postStmt,
		Body:   body,
		SrcPos: forTok.Pos,
	}, nil
}

// for_clause = local_var_init , ";" , [ expression ] , ";" , [ for_post ] | ";" , [ expression ] , ";" , [ for_post ] | assignment , ";" , [ expression ] , ";" , [ for_post ] | expression , [ ";" , [ expression ] , ";" , [ for_post ] ] ;
func (p *Parser) parseForClause() (ast.Stmt, ast.Expr, ast.Stmt, error) {
	var initStmt ast.Stmt
	switch {
	case p.curr.Type == lex.TokenKwVar:
		decl, err := p.parseLocalVarInit()
		if err != nil {
			return nil, nil, nil, err
		}
		initStmt = decl
		if _, err := p.expect(lex.TokenSemicolon); err != nil {
			return nil, nil, nil, err
		}

	case p.curr.Type == lex.TokenSemicolon:
		if err := p.advance(); err != nil {
			return nil, nil, nil, err
		}

	case p.curr.Type == lex.TokenIdent && p.peek.Type == lex.TokenAssign:
		assign, err := p.parseAssignment()
		if err != nil {
			return nil, nil, nil, err
		}
		initStmt = assign
		if _, err := p.expect(lex.TokenSemicolon); err != nil {
			return nil, nil, nil, err
		}

	default:
		expr, err := p.parseExpression()
		if err != nil {
			return nil, nil, nil, err
		}
		if p.curr.Type != lex.TokenSemicolon {
			// Цикл с предусловием: for expression { ... }
			return nil, expr, nil, nil
		}
		semiTok := p.curr
		if err := p.advance(); err != nil {
			return nil, nil, nil, err
		}
		initStmt = &ast.ExprStmt{Expr: expr, SrcPos: expr.Pos(), SemiPos: semiTok.Pos}
	}

	var cond ast.Expr
	if p.curr.Type != lex.TokenSemicolon {
		var err error
		cond, err = p.parseExpression()
		if err != nil {
			return nil, nil, nil, err
		}
	}
	if _, err := p.expect(lex.TokenSemicolon); err != nil {
		return nil, nil, nil, err
	}

	var postStmt ast.Stmt
	if p.curr.Type != lex.TokenLBrace {
		var err error
		postStmt, err = p.parseForPost()
		if err != nil {
			return nil, nil, nil, err
		}
	}
	return initStmt, cond, postStmt, nil
}

// for_post = assignment | expression ;
func (p *Parser) parseForPost() (ast.Stmt, error) {
	if p.curr.Type == lex.TokenIdent && p.peek.Type == lex.TokenAssign {
		return p.parseAssignment()
	}
	expr, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	return &ast.ExprStmt{Expr: expr, SrcPos: expr.Pos(), SemiPos: expr.Pos()}, nil
}

// break_statement = "break" , ";" ;
func (p *Parser) parseBreakStatement() (*ast.BreakStmt, error) {
	tok, err := p.expect(lex.TokenKwBreak)
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(lex.TokenSemicolon); err != nil {
		return nil, err
	}
	return &ast.BreakStmt{SrcPos: tok.Pos}, nil
}

// continue_statement = "continue" , ";" ;
func (p *Parser) parseContinueStatement() (*ast.ContinueStmt, error) {
	tok, err := p.expect(lex.TokenKwContinue)
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(lex.TokenSemicolon); err != nil {
		return nil, err
	}
	return &ast.ContinueStmt{SrcPos: tok.Pos}, nil
}

// return_statement = "return" , [ expression ] , ";" ;
func (p *Parser) parseReturnStatement() (*ast.ReturnStmt, error) {
	retTok, err := p.expect(lex.TokenKwReturn)
	if err != nil {
		return nil, err
	}
	var val ast.Expr
	if p.curr.Type != lex.TokenSemicolon {
		val, err = p.parseExpression()
		if err != nil {
			return nil, err
		}
	}
	if _, err := p.expect(lex.TokenSemicolon); err != nil {
		return nil, err
	}
	return &ast.ReturnStmt{Value: val, SrcPos: retTok.Pos}, nil
}

// assignment_statement = assignment , ";" ;
func (p *Parser) parseAssignmentStatement() (*ast.AssignStmt, error) {
	stmt, err := p.parseAssignment()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(lex.TokenSemicolon); err != nil {
		return nil, err
	}
	return stmt, nil
}

// assignment = identifier , "=" , expression ;
func (p *Parser) parseAssignment() (*ast.AssignStmt, error) {
	nameTok, err := p.expect(lex.TokenIdent)
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(lex.TokenAssign); err != nil {
		return nil, err
	}
	val, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	return &ast.AssignStmt{Name: nameTok.Lexeme, Value: val, SrcPos: nameTok.Pos}, nil
}

// expression_statement = expression , ";" ;
func (p *Parser) parseExpressionStatement() (*ast.ExprStmt, error) {
	expr, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	semiTok, err := p.expect(lex.TokenSemicolon)
	if err != nil {
		return nil, err
	}
	return &ast.ExprStmt{Expr: expr, SrcPos: expr.Pos(), SemiPos: semiTok.Pos}, nil
}

// expression = logical_or_expression ;
func (p *Parser) parseExpression() (ast.Expr, error) {
	return p.parseLogicalOrExpression()
}

// logical_or_expression = logical_and_expression , { "||" , logical_and_expression } ;
func (p *Parser) parseLogicalOrExpression() (ast.Expr, error) {
	left, err := p.parseLogicalAndExpression()
	if err != nil {
		return nil, err
	}
	for p.curr.Type == lex.TokenOr {
		opTok := p.curr
		if err := p.advance(); err != nil {
			return nil, err
		}
		right, err := p.parseLogicalAndExpression()
		if err != nil {
			return nil, err
		}
		left = &ast.BinaryExpr{Op: opTok.Type, Left: left, Right: right, SrcPos: opTok.Pos}
	}
	return left, nil
}

// logical_and_expression = equality_expression , { "&&" , equality_expression } ;
func (p *Parser) parseLogicalAndExpression() (ast.Expr, error) {
	left, err := p.parseEqualityExpression()
	if err != nil {
		return nil, err
	}
	for p.curr.Type == lex.TokenAnd {
		opTok := p.curr
		if err := p.advance(); err != nil {
			return nil, err
		}
		right, err := p.parseEqualityExpression()
		if err != nil {
			return nil, err
		}
		left = &ast.BinaryExpr{Op: opTok.Type, Left: left, Right: right, SrcPos: opTok.Pos}
	}
	return left, nil
}

// equality_expression = relational_expression , { ( "==" | "!=" ) , relational_expression } ;
func (p *Parser) parseEqualityExpression() (ast.Expr, error) {
	left, err := p.parseRelationalExpression()
	if err != nil {
		return nil, err
	}
	for p.curr.Type == lex.TokenEq || p.curr.Type == lex.TokenNotEq {
		opTok := p.curr
		if err := p.advance(); err != nil {
			return nil, err
		}
		right, err := p.parseRelationalExpression()
		if err != nil {
			return nil, err
		}
		left = &ast.BinaryExpr{Op: opTok.Type, Left: left, Right: right, SrcPos: opTok.Pos}
	}
	return left, nil
}

// relational_expression = additive_expression , { ( "<" | "<=" | ">" | ">=" ) , additive_expression } ;
func (p *Parser) parseRelationalExpression() (ast.Expr, error) {
	left, err := p.parseAdditiveExpression()
	if err != nil {
		return nil, err
	}
	for p.curr.Type == lex.TokenLt || p.curr.Type == lex.TokenLtEq ||
		p.curr.Type == lex.TokenGt || p.curr.Type == lex.TokenGtEq {
		opTok := p.curr
		if err := p.advance(); err != nil {
			return nil, err
		}
		right, err := p.parseAdditiveExpression()
		if err != nil {
			return nil, err
		}
		left = &ast.BinaryExpr{Op: opTok.Type, Left: left, Right: right, SrcPos: opTok.Pos}
	}
	return left, nil
}

// additive_expression = multiplicative_expression , { ( "+" | "-" ) , multiplicative_expression } ;
func (p *Parser) parseAdditiveExpression() (ast.Expr, error) {
	left, err := p.parseMultiplicativeExpression()
	if err != nil {
		return nil, err
	}
	for p.curr.Type == lex.TokenPlus || p.curr.Type == lex.TokenMinus {
		opTok := p.curr
		if err := p.advance(); err != nil {
			return nil, err
		}
		right, err := p.parseMultiplicativeExpression()
		if err != nil {
			return nil, err
		}
		left = &ast.BinaryExpr{Op: opTok.Type, Left: left, Right: right, SrcPos: opTok.Pos}
	}
	return left, nil
}

// multiplicative_expression = unary_expression , { ( "*" | "/" | "%" ) , unary_expression } ;
func (p *Parser) parseMultiplicativeExpression() (ast.Expr, error) {
	left, err := p.parseUnaryExpression()
	if err != nil {
		return nil, err
	}
	for p.curr.Type == lex.TokenStar || p.curr.Type == lex.TokenSlash || p.curr.Type == lex.TokenPercent {
		opTok := p.curr
		if err := p.advance(); err != nil {
			return nil, err
		}
		right, err := p.parseUnaryExpression()
		if err != nil {
			return nil, err
		}
		left = &ast.BinaryExpr{Op: opTok.Type, Left: left, Right: right, SrcPos: opTok.Pos}
	}
	return left, nil
}

// unary_expression = ( "-" | "!" ) , unary_expression | primary_expression ;
func (p *Parser) parseUnaryExpression() (ast.Expr, error) {
	if p.curr.Type == lex.TokenMinus || p.curr.Type == lex.TokenNot {
		opTok := p.curr
		if err := p.advance(); err != nil {
			return nil, err
		}
		operand, err := p.parseUnaryExpression()
		if err != nil {
			return nil, err
		}
		return &ast.UnaryExpr{Op: opTok.Type, Operand: operand, SrcPos: opTok.Pos}, nil
	}
	return p.parsePrimaryExpression()
}

// primary_expression = integer_literal | float_literal | "true" | "false" | identifier , [ call_suffix ] | "(" , expression , ")" ;
func (p *Parser) parsePrimaryExpression() (ast.Expr, error) {
	switch p.curr.Type {
	case lex.TokenInt:
		tok, err := p.expect(lex.TokenInt)
		if err != nil {
			return nil, err
		}
		val, err := strconv.ParseInt(tok.Lexeme, 10, 64)
		if err != nil {
			return nil, p.syntaxError(tok.Pos, "integer literal out of int64 range: %s", tok.Lexeme)
		}
		return &ast.IntLiteral{Value: val, SrcPos: tok.Pos}, nil

	case lex.TokenFloat:
		tok, err := p.expect(lex.TokenFloat)
		if err != nil {
			return nil, err
		}
		val, err := strconv.ParseFloat(tok.Lexeme, 64)
		if err != nil || math.IsInf(val, 0) || math.IsNaN(val) {
			return nil, p.syntaxError(tok.Pos, "float literal out of float64 range: %s", tok.Lexeme)
		}
		return &ast.FloatLiteral{Value: val, SrcPos: tok.Pos}, nil

	case lex.TokenKwTrue:
		tok, err := p.expect(lex.TokenKwTrue)
		if err != nil {
			return nil, err
		}
		return &ast.BoolLiteral{Value: true, SrcPos: tok.Pos}, nil

	case lex.TokenKwFalse:
		tok, err := p.expect(lex.TokenKwFalse)
		if err != nil {
			return nil, err
		}
		return &ast.BoolLiteral{Value: false, SrcPos: tok.Pos}, nil

	case lex.TokenIdent:
		if p.inGlobalInit {
			return nil, p.syntaxError(p.curr.Pos, "identifier %q is not allowed in global initializer", p.curr.Lexeme)
		}
		identTok, err := p.expect(lex.TokenIdent)
		if err != nil {
			return nil, err
		}
		if p.curr.Type == lex.TokenDot || p.curr.Type == lex.TokenLParen {
			return p.parseCallSuffix(identTok)
		}
		return &ast.IdentExpr{Name: identTok.Lexeme, SrcPos: identTok.Pos}, nil

	case lex.TokenLParen:
		if err := p.advance(); err != nil {
			return nil, err
		}
		expr, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		if _, err := p.expect(lex.TokenRParen); err != nil {
			return nil, err
		}
		if call, ok := expr.(*ast.CallExpr); ok {
			call.Parenthesized = true
		}
		return expr, nil

	default:
		return nil, p.syntaxError(p.curr.Pos, "unexpected token %s in expression", formatToken(p.curr))
	}
}

// call_suffix = [ "." , identifier ] , "(" , [ argument_list ] , ")" ;
func (p *Parser) parseCallSuffix(first lex.Token) (*ast.CallExpr, error) {
	funcName := first.Lexeme
	if p.curr.Type == lex.TokenDot {
		if err := p.advance(); err != nil {
			return nil, err
		}
		second, err := p.expect(lex.TokenIdent)
		if err != nil {
			return nil, err
		}
		funcName += "." + second.Lexeme
	}
	if _, err := p.expect(lex.TokenLParen); err != nil {
		return nil, err
	}
	var args []ast.Expr
	if p.curr.Type != lex.TokenRParen {
		var err error
		args, err = p.parseArgumentList()
		if err != nil {
			return nil, err
		}
	}
	if _, err := p.expect(lex.TokenRParen); err != nil {
		return nil, err
	}
	return &ast.CallExpr{Callee: funcName, Args: args, SrcPos: first.Pos}, nil
}

// argument_list = expression , { "," , expression } ;
func (p *Parser) parseArgumentList() ([]ast.Expr, error) {
	first, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	args := []ast.Expr{first}
	for p.curr.Type == lex.TokenComma {
		if err := p.advance(); err != nil {
			return nil, err
		}
		arg, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		args = append(args, arg)
	}
	return args, nil
}

func formatToken(tok lex.Token) string {
	if tok.Type == lex.TokenEOF {
		return "EOF"
	}
	return fmt.Sprintf("%q", tok.Lexeme)
}

func tokenTypeName(tt lex.TokenType) string {
	switch tt {
	case lex.TokenEOF:
		return "EOF"
	case lex.TokenIdent:
		return "identifier"
	case lex.TokenInt:
		return "integer literal"
	case lex.TokenFloat:
		return "float literal"
	case lex.TokenKwFunc:
		return "'func'"
	case lex.TokenKwVar:
		return "'var'"
	case lex.TokenKwIf:
		return "'if'"
	case lex.TokenKwElse:
		return "'else'"
	case lex.TokenKwFor:
		return "'for'"
	case lex.TokenKwBreak:
		return "'break'"
	case lex.TokenKwContinue:
		return "'continue'"
	case lex.TokenKwReturn:
		return "'return'"
	case lex.TokenKwTrue:
		return "'true'"
	case lex.TokenKwFalse:
		return "'false'"
	case lex.TokenAssign:
		return "'='"
	case lex.TokenLParen:
		return "'('"
	case lex.TokenRParen:
		return "')'"
	case lex.TokenLBrace:
		return "'{'"
	case lex.TokenRBrace:
		return "'}'"
	case lex.TokenSemicolon:
		return "';'"
	case lex.TokenComma:
		return "','"
	case lex.TokenDot:
		return "'.'"
	default:
		return fmt.Sprintf("token(%d)", tt)
	}
}
