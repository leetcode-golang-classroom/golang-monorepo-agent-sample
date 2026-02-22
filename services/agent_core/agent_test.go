package agent_core

import "testing"

func TestRespond(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "trim input", input: "  hi  ", want: "[demo] hi"},
		{name: "empty input", input: "   ", want: "[demo] (no input)"},
	}

	ag := New("demo")

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ag.Respond(tt.input)
			if got != tt.want {
				t.Fatalf("expected %q, got %q", tt.want, got)
			}
		})
	}
}
