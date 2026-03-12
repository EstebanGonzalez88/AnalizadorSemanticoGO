package main

func SyntaxAnalyzer(tokens []string) (bool, string) {

	foundFor := false

	for _, token := range tokens {

		if token == "for" {
			foundFor = true
		}
	}

	if !foundFor {
		return false, "No se encontró la estructura for"
	}

	return true, "Sintaxis válida"
}
