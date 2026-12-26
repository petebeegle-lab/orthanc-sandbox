// Package greet says hello, welcome and goodbye. It exists so orthanc's development instance has
// real code to plan and build against.
package greet

// Hello returns a greeting for name.
func Hello(name string) string {
	return "Hello, " + name + "!"
}

// Welcome returns a welcome for name, or a bare "Welcome!" when name is empty.
func Welcome(name string) string {
	if name == "" {
		return "Welcome!"
	}
	return "Welcome, " + name + "!"
}

// Goodbye returns a farewell for name.
func Goodbye(name string) string {
	return "Goodbye, " + name + "!"
}
