package main

import "strings"

func AnalyzeCode(code string) string {

	tokens := LexicalAnalyzer(code)

	ok, message := SyntaxAnalyzer(tokens)

	if !ok {
		return "Error sintáctico: " + message
	}

	okSem, semMessage := SemanticAnalyzer(tokens)

	if !okSem {
		return "Error semántico: " + semMessage
	}

	return "Código correcto sintáctica y semánticamente"
}

func LexicalAnalyzer(code string) []string {

	separators := []string{"(", ")", "{", "}", ";", "<=", "++", "="}

	for _, s := range separators {
		code = strings.ReplaceAll(code, s, " "+s+" ")
	}

	tokens := strings.Fields(code)

	return tokens
}
