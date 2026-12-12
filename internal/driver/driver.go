package driver

import (
	"io"

	"compiler/internal/codegen"
	"compiler/internal/lex"
	"compiler/internal/parser"
	"compiler/internal/sema"
	"compiler/internal/vm"
)

func Interpret(in io.Reader, out io.Writer, path string) error {
	lx, err := lex.FromFile(path)
	if err != nil {
		return err
	}
	p, err := parser.New(lx)
	if err != nil {
		return err
	}
	astProg, err := p.ParseProgram()
	if err != nil {
		return err
	}
	semRes, err := sema.Analyze(astProg)
	if err != nil {
		return err
	}
	vmProg, err := codegen.Generate(astProg, semRes)
	if err != nil {
		return err
	}
	return vm.New(in, out).Run(vmProg)
}
