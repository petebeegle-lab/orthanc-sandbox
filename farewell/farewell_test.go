package farewell

import "testing"

func TestGoodbye(t *testing.T) {
	got := Goodbye("Frodo")
	want := "Goodbye, Frodo!"
	if got != want {
		t.Errorf("Goodbye(%q) = %q, want %q", "Frodo", got, want)
	}
}
