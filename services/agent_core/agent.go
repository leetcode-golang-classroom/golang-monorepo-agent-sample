package agent_core

import (
	"fmt"
	"strings"
)

// Agent is a minimal agent that formats responses with a name prefix.
type Agent struct {
	Name string
}

// New creates a new Agent instance with the provided name.
func New(name string) *Agent {
	return &Agent{Name: name}
}

// Respond formats the input and returns a response string.
func (a *Agent) Respond(input string) string {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return fmt.Sprintf("[%s] (no input)", a.Name)
	}
	return fmt.Sprintf("[%s] %s", a.Name, trimmed)
}
