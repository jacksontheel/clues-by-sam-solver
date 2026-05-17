package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	var r io.Reader
	if len(os.Args) > 1 {
		f, err := os.Open(os.Args[1])
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
		defer f.Close()
		r = f
	} else {
		r = os.Stdin
	}

	prog, err := dslParser.Parse("", r)
	if err != nil {
		fmt.Fprintf(os.Stderr, "parse error: %v\n", err)
		os.Exit(1)
	}

	names := collectNames(prog)
	n := len(names)

	var valid []Assignment
	for mask := 0; mask < (1 << n); mask++ {
		asgn := make(Assignment, n)
		for i, name := range names {
			if (mask>>i)&1 == 1 {
				asgn[name] = Criminal
			} else {
				asgn[name] = Innocent
			}
		}
		if isValid(asgn, prog) {
			valid = append(valid, asgn)
		}
	}

	if len(valid) == 0 {
		fmt.Fprintln(os.Stderr, "error: contradictory constraints — no valid assignment exists")
		os.Exit(1)
	}

	v := verdicts(names, valid)
	for _, name := range names {
		fmt.Printf("%s: %s\n", name, v[name])
	}
}
