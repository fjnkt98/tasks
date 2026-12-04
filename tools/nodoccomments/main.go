package main

import (
	"fmt"
	"os"
)

func main() {
	root := "."
	if len(os.Args) > 1 {
		root = os.Args[1]
	}

	findings, err := checkPath(root)
	if err != nil {
		fmt.Fprintf(os.Stderr, "nodoccomments: %v\n", err)
		os.Exit(2)
	}
	for _, f := range findings {
		fmt.Fprintf(os.Stdout, "%s: documentation comment is forbidden (directives like //go: and //nolint: are allowed): %s\n", f.pos, truncate(f.text, 60))
	}
	if len(findings) > 0 {
		os.Exit(1)
	}
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}
