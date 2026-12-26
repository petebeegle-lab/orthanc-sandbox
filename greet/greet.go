// Package greet says hello, good morning, thanks, welcome and goodbye. It exists so orthanc's development instance has
// real code to plan and build against.
package greet

import "strings"

// Hello returns a greeting for name.
func Hello(name string) string {
	return "Hello, " + name + "!"
}

// Morning returns a good-morning greeting for name, or a bare "Good morning!" when
// name is empty. It trims whitespace around name first.
func Morning(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return "Good morning!"
	}
	return "Good morning, " + name + "!"
}

// Thanks returns a thank-you for name, or a bare "Thanks!" when name is empty.
func Thanks(name string) string {
	if name == "" {
		return "Thanks!"
	}
	return "Thanks, " + name + "!"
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
