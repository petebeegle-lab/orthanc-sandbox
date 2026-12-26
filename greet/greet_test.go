package greet

import "testing"

func TestHello(t *testing.T) {
	if got := Hello("orthanc"); got != "Hello, orthanc!" {
		t.Errorf("Hello = %q", got)
	}
}

func TestGoodbye(t *testing.T) {
	if got := Goodbye("orthanc"); got != "Goodbye, orthanc!" {
		t.Errorf("Goodbye = %q", got)
	}
}

func TestFarewell(t *testing.T) {
	tests := []struct {
		name   string
		who    string
		formal bool
		want   string
	}{
		{"formal", "orthanc", true, "Farewell, orthanc."},
		{"informal", "orthanc", false, "See you, orthanc!"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Farewell(tt.who, tt.formal); got != tt.want {
				t.Errorf("Farewell(%q, %t) = %q, want %q", tt.who, tt.formal, got, tt.want)
			}
		})
	}
}
