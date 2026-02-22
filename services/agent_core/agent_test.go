package agent_core

import "testing"

func TestRespond(t *testing.T) {
	ag := New("demo")
	got := ag.Respond("  hi  ")
	want := "[demo] hi"
	if got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

func TestRespondEmpty(t *testing.T) {
	ag := New("demo")
	got := ag.Respond("   ")
	want := "[demo] (no input)"
	if got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}
