package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: go run main.go token.go splitter.go dfa.go <path/to/input.cpp>")
		os.Exit(1)
	}

	content, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading file: %v\n", err)
		os.Exit(1)
	}

	lexemes := Split(string(content))
	fmt.Println(lexemes)
	tokens, ok := multiDFA(lexemes)
	if !ok {
		fmt.Fprintln(os.Stderr, "Input ditolak: ditemukan lexeme yang tidak valid")
		os.Exit(1)
	}
	fmt.Println(FormatTokens(tokens))
}
