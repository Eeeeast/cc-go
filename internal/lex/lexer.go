package lex

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"unicode/utf8"
)

type ParseError struct {
	Pos SrcPos
	Msg string
}

func (e *ParseError) Error() string {
	return e.Pos.FormatError(e.Msg)
}

func NewParseError(pos SrcPos, msg string) *ParseError {
	return &ParseError{
		Pos: pos,
		Msg: msg,
	}
}

func isIdentStart(ch rune) bool {
	return (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || ch == '_'
}

func isIdentCh(ch rune) bool {
	return isIdentStart(ch) || (ch >= '0' && ch <= '9')
}

type Lexer struct {
	input   string
	idx     int
	srcName string
	lineNo  int
	colNo   int
}

func NewLexer(inputStr string, srcName string) *Lexer {
	inputStr = strings.TrimPrefix(inputStr, "\ufeff")
	return &Lexer{
		input:   inputStr,
		idx:     0,
		srcName: srcName,
		lineNo:  1,
		colNo:   1,
	}
}

func FromFile(fileName string) (*Lexer, error) {
	data, err := os.ReadFile(fileName)
	if err != nil {
		return nil, fmt.Errorf("unreadable input file %q: %w", fileName, err)
	}
	return NewLexer(string(data), fileName), nil
}

func (l *Lexer) GetPos() SrcPos {
	return NewSrcPos(l.srcName, l.lineNo, l.colNo)
}

func (l *Lexer) NextToken() (Token, error) {
	err := l.eatWS()
	if err != nil {
		return Token{}, err
	}
	pos := l.GetPos()
	if l.eof() {
		return Token{Type: TokenEOF, Lexeme: "", Pos: pos}, nil
	}

	saved := *l
	startIdx := l.idx
	ch := l.peekCh()

	state := daRoot
	for !l.eof() {
		next, ok := defaultTrie.Step(state, l.peekCh())
		if !ok {
			break
		}
		l.eatCh()
		state = next
	}

	if isIdentStart(ch) {
		if (!l.eof() && isIdentCh(l.peekCh())) || defaultTrie.output[state] == TokenNone {
			for !l.eof() && isIdentCh(l.peekCh()) {
				l.eatCh()
			}
			return Token{Type: TokenIdent, Lexeme: l.input[startIdx:l.idx], Pos: pos}, nil
		}
		return Token{Type: defaultTrie.output[state], Lexeme: l.input[startIdx:l.idx], Pos: pos}, nil
	}

	if tt := defaultTrie.output[state]; tt != TokenNone {
		return Token{Type: tt, Lexeme: l.input[startIdx:l.idx], Pos: pos}, nil
	}

	if ch >= '0' && ch <= '9' {
		return l.readNumber(pos)
	}
	if ch == '"' {
		strVal, err := l.readString()
		return Token{Type: TokenString, Lexeme: strVal, Pos: pos}, err
	}

	*l = saved
	return Token{}, NewParseError(pos, fmt.Sprintf("unexpected character %q", ch))
}

func (l *Lexer) TokenizeAll() ([]Token, error) {
	var tokens []Token
	for {
		tok, err := l.NextToken()
		if err != nil {
			return nil, err
		}
		tokens = append(tokens, tok)
		if tok.Type == TokenEOF {
			return tokens, nil
		}
	}
}

func (l *Lexer) eof() bool {
	return l.idx >= len(l.input)
}

func (l *Lexer) peekCh() rune {
	if l.idx >= len(l.input) {
		return 0
	}
	r, _ := utf8.DecodeRuneInString(l.input[l.idx:])
	return r
}

func (l *Lexer) peekNextCh() rune {
	if l.eof() {
		return 0
	}
	_, width := utf8.DecodeRuneInString(l.input[l.idx:])
	nextIdx := l.idx + width
	if nextIdx >= len(l.input) {
		return 0
	}
	r, _ := utf8.DecodeRuneInString(l.input[nextIdx:])
	return r
}

func (l *Lexer) eatCh() rune {
	if l.eof() {
		return 0
	}
	ch, width := utf8.DecodeRuneInString(l.input[l.idx:])
	l.idx += width

	if ch == '\n' {
		l.lineNo++
		l.colNo = 1
	} else {
		l.colNo++
	}
	return ch
}

func (l *Lexer) matchChar(ch rune) bool {
	if l.peekCh() == ch {
		l.eatCh()
		return true
	}
	return false
}

func (l *Lexer) peekChars(chars []rune) bool {
	bytePos := l.idx
	for _, expected := range chars {
		if bytePos >= len(l.input) {
			return false
		}
		r, width := utf8.DecodeRuneInString(l.input[bytePos:])
		if r != expected {
			return false
		}
		bytePos += width
	}
	return true
}

func (l *Lexer) matchChars(chars []rune) bool {
	if !l.peekChars(chars) {
		return false
	}
	for range chars {
		l.eatCh()
	}
	return true
}

func (l *Lexer) eatComment() {
	for !l.eof() {
		ch := l.eatCh()
		if ch == '\n' || ch == '\r' {
			break
		}
	}
}

func (l *Lexer) eatMultiComment() error {
	for !l.eof() {
		if l.matchChars([]rune{'*', '/'}) {
			return nil
		}
		l.eatCh()
	}
	return NewParseError(l.GetPos(), "unexpected end of input inside multi-line comment")
}

func (l *Lexer) eatWS() error {
	for !l.eof() {
		switch {
		case l.matchChars([]rune{'/', '/'}):
			l.eatComment()
		case l.matchChars([]rune{'/', '*'}):
			err := l.eatMultiComment()
			if err != nil {
				return err
			}
		case strings.ContainsRune(" \t\n\r", l.peekCh()):
			l.eatCh()
		default:
			return nil
		}
	}
	return nil
}

func (l *Lexer) readString() (string, error) {
	startIdx := l.idx

	pos := l.GetPos()
	if !l.matchChar('"') {
		return "", NewParseError(pos, `expected opening quote '"'`)
	}

	for {
		pos = l.GetPos()

		if l.eof() {
			return "", NewParseError(pos, "unexpected end of input inside string literal")
		}

		switch l.peekCh() {
		case '\n':
			return "", NewParseError(pos, "unexpected new line inside string literal")
		case '\r':
			return "", NewParseError(pos, "unexpected carriage return inside string literal")
		case '"':
			l.eatCh()
			return l.input[startIdx:l.idx], nil
		case '\\':
			l.eatCh()
			if l.eof() {
				return "", NewParseError(pos, "unexpected end of input after '\\'")
			}

			esc := l.eatCh()
			switch esc {
			case '"', '\\', 'r', 'n', 't':
			default:
				return "", NewParseError(pos, fmt.Sprintf("unknown escape sequence '\\%c'", esc))
			}
		default:
			l.eatCh()
		}
	}
}

func (l *Lexer) readDigits() string {
	startIdx := l.idx
	for !l.eof() && l.peekCh() >= '0' && l.peekCh() <= '9' {
		l.eatCh()
	}
	return l.input[startIdx:l.idx]
}

func (l *Lexer) readNumber(pos SrcPos) (Token, error) {
	startIdx := l.idx
	l.readDigits()

	if l.peekCh() == '.' && l.peekNextCh() >= '0' && l.peekNextCh() <= '9' {
		l.eatCh()
		l.readDigits()
		lexeme := l.input[startIdx:l.idx]
		val, err := strconv.ParseFloat(lexeme, 64)
		if err != nil || math.IsInf(val, 0) || math.IsNaN(val) {
			return Token{}, NewParseError(pos, fmt.Sprintf("float literal out of float64 range: %s", lexeme))
		}
		return Token{Type: TokenFloat, Lexeme: lexeme, Pos: pos}, nil
	}

	lexeme := l.input[startIdx:l.idx]
	if _, err := strconv.ParseInt(lexeme, 10, 64); err != nil {
		return Token{}, NewParseError(pos, fmt.Sprintf("integer literal out of int64 range: %s", lexeme))
	}
	return Token{Type: TokenInt, Lexeme: lexeme, Pos: pos}, nil
}
