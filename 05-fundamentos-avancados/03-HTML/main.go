// Este programa demonstra como servir páginas HTML usando templates em Go.
// Utiliza o pacote html/template para processar arquivos HTML com dados dinâmicos.
// Templates permitem separar a lógica de apresentação do código Go, facilitando
// a criação de páginas web dinâmicas. Demonstra parsing de templates e execução
// com dados estruturados.
package main

import (
	"html/template" // Pacote para processamento de templates HTML
	"log"           // Pacote para logging
	"net/http"      // Pacote para servidor HTTP
)

// temp é uma variável global que armazena os templates parseados.
// template.Must garante que o parsing seja bem-sucedido ou causa panic.
var temp *template.Template

// User representa um usuário com nome e email.
// Esta struct será passada para o template para renderização dinâmica.
type User struct {
	Nome  string // Nome do usuário
	Email string // Email do usuário
}

func main() {
	// Parseia todos os arquivos .html no diretório atual
	// template.ParseGlob carrega templates de arquivos que correspondem ao padrão
	// template.Must causa panic se houver erro no parsing
	temp = template.Must(template.ParseGlob("*.html"))

	// Registra handler para a rota "/home"
	http.HandleFunc("/home", func(w http.ResponseWriter, r *http.Request) {
		// Cria uma instância de User com dados
		u := User{"Pedro", "pedrocvaranda@gmail.com"}

		// Executa o template "home.html" com os dados do usuário
		// temp.ExecuteTemplate escreve o HTML renderizado para o ResponseWriter
		temp.ExecuteTemplate(w, "home.html", u)
	})

	// Inicia o servidor na porta 5000
	log.Fatal(http.ListenAndServe(":5000", nil))
}
