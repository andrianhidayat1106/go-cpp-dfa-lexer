package main

func huruf(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

func digit(c byte) bool {
	return c >= '0' && c <= '9'
}

func dfaVariable(s string) bool {
	if len(s) == 0 || !(huruf(s[0]) || s[0] == '_') {
		return false
	}
	for i := 1; i < len(s); i++ {
		if !(huruf(s[i]) || digit(s[i]) || s[i] == '_') {
			return false
		}
	}
	return true
}

func dfaInteger(s string) bool {
	if len(s) == 0 {
		return false
	}
	for i := 0; i < len(s); i++ {
		if !digit(s[i]) {
			return false
		}
	}
	return true
}

func dfaAssignOp(s string) bool {
	return s == "="
}

func dfaArithOp(s string) bool {
	switch s {
	case "+", "-", "*", "/":
		return true
	}
	return false
}

func dfaDelimiter(s string) string {
	switch s {
	case "(":
		return "LPAREN"
	case ")":
		return "RPAREN"
	case ";":
		return "SEMI"
	}
	return ""
}

func multiDFA(lexemes []string) ([]string, bool) {
	tokens := make([]string, 0, len(lexemes))
	for _, word := range lexemes {
		var token string
		switch {
		case dfaVariable(word):
			token = "VAR"
		case dfaInteger(word):
			token = "INT_LIT"
		case dfaAssignOp(word):
			token = "ASSIGN"
		case dfaArithOp(word):
			token = "ARITH_OP"
		default:
			token = dfaDelimiter(word)
		}
		if token == "" {
			return nil, false
		}
		tokens = append(tokens, token)
	}
	return tokens, true
}
