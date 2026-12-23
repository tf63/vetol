package rules

import "slices"

type Config struct {
	Mode  Mode
	Rules []Rule
}

func (c *Config) IsValid(commands []string) bool {
	switch c.Mode {
	case ModeAllowlist:
		return c.matchesAny(commands)
	case ModeDenylist:
		return !c.matchesAny(commands)
	default:
		return false
	}
}

func (c *Config) matchesAny(commands []string) bool {
	return slices.ContainsFunc(c.Rules, func(rule Rule) bool {
		return rule.Matches(commands)
	})
}
