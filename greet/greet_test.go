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
