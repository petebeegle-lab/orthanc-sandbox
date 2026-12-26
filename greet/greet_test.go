package greet

import "testing"

func TestHello(t *testing.T) {
	if got := Hello("orthanc"); got != "Hello, orthanc!" {
		t.Errorf("Hello = %q", got)
	}
}

func TestMorning(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: "named", in: "orthanc", want: "Good morning, orthanc!"},
		{name: "empty name", in: "", want: "Good morning!"},
		{name: "spaces around name", in: "  orthanc  ", want: "Good morning, orthanc!"},
		{name: "only spaces", in: "   ", want: "Good morning!"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Morning(tt.in); got != tt.want {
				t.Errorf("Morning(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestThanks(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: "named", in: "orthanc", want: "Thanks, orthanc!"},
		{name: "empty name", in: "", want: "Thanks!"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Thanks(tt.in); got != tt.want {
				t.Errorf("Thanks(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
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
