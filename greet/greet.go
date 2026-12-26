// Package greet says hello and goodbye. It exists so orthanc's development instance has
// real code to plan and build against.
package greet

// Hello returns a greeting for name.
func Hello(name string) string {
	return "Hello, " + name + "!"
}

// Goodbye returns a farewell for name.
func Goodbye(name string) string {
	return "Goodbye, " + name + "!"
}

// Farewell returns a parting message for name, worded formally if formal is true.
func Farewell(name string, formal bool) string {
	if formal {
		return "Farewell, " + name + "."
	}
	return "See you, " + name + "!"
}
