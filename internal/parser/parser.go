package parser

import (
	"fmt"
	"strings"

	"mvdan.cc/sh/v3/syntax"
)

type CommandSequence struct {
	Commands []string
	Source   string
}

type Parser struct{}

func NewParser() *Parser {
	return &Parser{}
}

func (p *Parser) ExtractCommandSequences(commandStr string) ([]CommandSequence, error) {
	reader := strings.NewReader(commandStr)
	file, err := syntax.NewParser().Parse(reader, "")
	if err != nil {
		return nil, fmt.Errorf("failed to parse command: %w", err)
	}

	var sequences []CommandSequence
	syntax.Walk(file, func(node syntax.Node) bool {
		switch n := node.(type) {
		case *syntax.CallExpr:
			p.extractFromCallExpr(commandStr, n, &sequences)
		}
		return true
	})

	return sequences, nil
}

func (p *Parser) extractFromCallExpr(
	commandStr string,
	call *syntax.CallExpr,
	sequences *[]CommandSequence,
) {
	if call == nil || len(call.Args) == 0 {
		return
	}

	var commands []string

	for _, arg := range call.Args {
		for _, part := range arg.Parts {
			switch v := part.(type) {
			case *syntax.Lit:
				commands = append(commands, v.Value)
			case *syntax.DblQuoted:
				if v != nil {
					for _, p := range v.Parts {
						if lit, ok := p.(*syntax.Lit); ok {
							commands = append(commands, lit.Value)
						}
					}
				}
			case *syntax.SglQuoted:
				if v != nil {
					commands = append(commands, v.Value)
				}
			}
		}
	}

	if len(commands) > 0 {
		*sequences = append(*sequences, CommandSequence{
			Commands: commands,
			Source:   commandStr[call.Pos().Offset():call.End().Offset()],
		})
	}
}
