// Package greet says hello. It exists so orthanc's development instance has
// real code to plan and build against.
package greet

// Hello returns a greeting for name.
func Hello(name string) string {
	return "Hello, " + name + "!"
}
