package main

import "strings"

func isWhitespace(b byte) bool {
	return b == ' ' || b == '\t' || b == '\n' || b == '\r'
}

func isSingleCharToken(b byte) bool {
	switch b {
	case '=', '+', '-', '*', '/', '(', ')', ';':
		return true
	default:
		return false
	}
}

func Split(input string) []string {
	result := make([]string, 0)
	var current strings.Builder

	flushCurrent := func() {
		if current.Len() > 0 {
			result = append(result, current.String())
			current.Reset()
		}
	}

	for i := 0; i < len(input); i++ {
		ch := input[i]
		if isWhitespace(ch) {
			flushCurrent()
			continue
		}
		if isSingleCharToken(ch) {
			flushCurrent()
			result = append(result, string(ch))
			continue
		}
		current.WriteByte(ch)
	}
	flushCurrent()

	return result
}
