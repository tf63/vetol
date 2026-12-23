package validator

import (
	"fmt"
	"strings"

	"github.com/tf63/vetol/internal/parser"
	"github.com/tf63/vetol/internal/rules"
)

type ValidationResult struct {
	Valid             bool
	ViolatedCommands  []string
	AllowedCommands   []string
	ForbiddenCommands []string
}

type Validator struct {
	parser *parser.Parser
	config *rules.Config
}

func NewValidator(config *rules.Config) *Validator {
	return &Validator{
		parser: parser.NewParser(),
		config: config,
	}
}

func (v *Validator) Validate(commandStr string) (ValidationResult, error) {
	sequences, err := v.parser.ExtractCommandSequences(commandStr)
	if err != nil {
		return ValidationResult{}, fmt.Errorf("failed to parse command: %w", err)
	}

	result := ValidationResult{
		Valid:             true,
		ViolatedCommands:  []string{},
		AllowedCommands:   []string{},
		ForbiddenCommands: []string{},
	}

	for _, seq := range sequences {
		if !v.config.IsValid(seq.Commands) {
			result.Valid = false
			result.ViolatedCommands = append(
				result.ViolatedCommands,
				strings.Join(seq.Commands, " "),
			)
		}
	}

	return result, nil
}
