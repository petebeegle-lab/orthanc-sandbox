package greet

import "testing"

func TestHello(t *testing.T) {
	if got := Hello("orthanc"); got != "Hello, orthanc!" {
		t.Errorf("Hello = %q", got)
	}
}

func TestWelcome(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: "named", in: "orthanc", want: "Welcome, orthanc!"},
		{name: "empty name", in: "", want: "Welcome!"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Welcome(tt.in); got != tt.want {
				t.Errorf("Welcome(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestGoodbye(t *testing.T) {
	if got := Goodbye("orthanc"); got != "Goodbye, orthanc!" {
		t.Errorf("Goodbye = %q", got)
	}
}
