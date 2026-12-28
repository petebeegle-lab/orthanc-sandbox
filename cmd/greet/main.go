// Command greet prints a greeting for the name given as its only argument.
package main

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/petebeegle-lab/orthanc-sandbox/greet"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run greets the name in args on stdout and returns the process's exit code:
// 0, or 2 with an error on stderr unless args is exactly one non-blank name.
func run(args []string, stdout, stderr io.Writer) int {
	if len(args) != 1 || strings.TrimSpace(args[0]) == "" {
		fmt.Fprintln(stderr, "greet: want exactly one non-blank name")
		fmt.Fprintln(stderr, "usage: greet <name>")
		return 2
	}
	fmt.Fprintln(stdout, greet.Hello(args[0]))
	return 0
}
