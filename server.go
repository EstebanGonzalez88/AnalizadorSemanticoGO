package main

import (
	"fmt"
	"io"
	"net/http"
)

func main() {

	fs := http.FileServer(http.Dir("./web"))
	http.Handle("/", fs)

	http.HandleFunc("/analyze", analyzeHandler)

	fmt.Println("Servidor corriendo en http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}

func analyzeHandler(w http.ResponseWriter, r *http.Request) {

	body, _ := io.ReadAll(r.Body)
	code := string(body)

	result := AnalyzeCode(code)

	w.Write([]byte(result))
}
