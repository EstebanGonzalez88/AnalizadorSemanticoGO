package main

func SemanticAnalyzer(tokens []string) (bool, string) {

	varDeclared := false

	for i := 0; i < len(tokens); i++ {

		if tokens[i] == "var" && tokens[i+1] == "i" && tokens[i+2] == "int" {
			varDeclared = true
		}
	}

	if !varDeclared {
		return false, "La variable i no fue declarada como int"
	}

	for i := 0; i < len(tokens); i++ {

		if tokens[i] == "i" && tokens[i+1] == "<=" {

			if tokens[i+2] != "10" {
				return false, "Comparación incorrecta"
			}
		}
	}

	return true, "Semántica válida"
}
