package rules

import (
	"slices"
	"strings"
)

type Mode string

const (
	ModeAllowlist Mode = "allowlist"
	ModeDenylist  Mode = "denylist"
)

type Rule struct {
	Command string
	Include []string
	Exclude []string
}

func (r *Rule) Matches(commands []string) bool {
	if len(commands) == 0 || r.Command == "" {
		return false
	}

	ruleCommands := strings.Fields(r.Command)
	if len(ruleCommands) > len(commands) ||
		!slices.Equal(commands[:len(ruleCommands)], ruleCommands) {
		return false
	}

	options := commands[len(ruleCommands):]
	matches := func(pattern string) bool {
		return optionMatches(options, pattern)
	}
	missing := func(pattern string) bool {
		return !matches(pattern)
	}

	return !slices.ContainsFunc(r.Include, missing) && !slices.ContainsFunc(r.Exclude, matches)
}

func optionMatches(options []string, pattern string) bool {
	if strings.HasPrefix(pattern, "--") {
		return slices.ContainsFunc(options, func(opt string) bool {
			return opt == pattern || strings.HasPrefix(opt, pattern+"=")
		})
	}

	if strings.HasPrefix(pattern, "-") && len(pattern) > 1 {
		for _, ch := range pattern[1:] {
			if !slices.ContainsFunc(options, func(opt string) bool {
				return isShortFlag(opt) && strings.ContainsRune(opt[1:], ch)
			}) {
				return false
			}
		}
		return true
	}

	return slices.Contains(options, pattern)
}

func isShortFlag(opt string) bool {
	return strings.HasPrefix(opt, "-") && !strings.HasPrefix(opt, "--")
}
