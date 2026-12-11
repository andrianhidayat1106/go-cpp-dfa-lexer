package main

import "strings"

type Token string

const (
	VAR      Token = "VAR"
	INT_LIT  Token = "INT_LIT"
	ASSIGN   Token = "ASSIGN"
	ARITH_OP Token = "ARITH_OP"
	LPAREN   Token = "LPAREN"
	RPAREN   Token = "RPAREN"
	SEMI     Token = "SEMI"
)

func FormatTokens(tokens []Token) string {
	parts := make([]string, len(tokens))
	for i, t := range tokens {
		parts[i] = string(t)
	}
	return "[" + strings.Join(parts, ", ") + "]"
}
