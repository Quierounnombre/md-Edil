package main

import (
	"mdedil/rules/kit/parse"
	"os"
	"fmt"
)

func main() {
	if len(os.Args) != ARGS_WANT {	// ARGS_WANT = 2 in defines.go
		fmt.Fprintln(os.Stderr, "usage: md-edil FILE.md")
		os.Exit(EXIT_CODE)
	}
	path := os.Args[1]
	src, err := os.ReadFile(path)
	if err != nil {
	}
	nodes := parse.Parse(src)
	for _, node := range nodes {
		fmt.Println(node.Line, node.Kind, node.Text)
	}
}
