// Command greet prints a greeting for the name given as its argument, in upper
// case when the -shout flag comes before the name.
package main

import (
	"flag"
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
// 0, or 2 with usage on stderr unless args is exactly one non-blank name after
// any flags.
func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("greet", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() { fmt.Fprintln(stderr, "usage: greet [-shout] <name>") }
	shout := fs.Bool("shout", false, "print the greeting in upper case")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 1 || strings.TrimSpace(fs.Arg(0)) == "" {
		fmt.Fprintln(stderr, "greet: want exactly one non-blank name")
		fs.Usage()
		return 2
	}
	greeting := greet.Hello(fs.Arg(0))
	if *shout {
		greeting = strings.ToUpper(greeting)
	}
	fmt.Fprintln(stdout, greeting)
	return 0
}
