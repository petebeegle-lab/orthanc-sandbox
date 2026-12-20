package greet

import "testing"

func TestHello(t *testing.T) {
	if got := Hello("orthanc"); got != "Hello, orthanc!" {
		t.Errorf("Hello = %q", got)
	}
}
