// Este programa demonstra como criar um servidor HTTP simples em Go.
// Utiliza o pacote net/http para configurar rotas e handlers que respondem
// a requisições HTTP. Demonstra conceitos fundamentais de servidores web:
// registro de handlers, tratamento de requisições e respostas HTTP.
package main

import (
	"log"      // Pacote para logging
	"net/http" // Pacote para funcionalidades HTTP
)

func main() {
	// Registra handler para a rota "/home"
	// http.HandleFunc associa uma função handler a um padrão de URL
	// Quando uma requisição GET para "/home" é recebida, a função anônima é executada
	http.HandleFunc("/home", func(w http.ResponseWriter, r *http.Request) {
		// Escreve resposta para o cliente
		// w.Write envia bytes como corpo da resposta HTTP
		w.Write([]byte("Olá Mundo!"))
	})

	// Registra handler para a rota "/users"
	http.HandleFunc("/users", func(w http.ResponseWriter, r *http.Request) {
		// Resposta diferente para esta rota
		w.Write([]byte("Carregar Usuários!"))
	})

	// Inicia o servidor HTTP na porta 5000
	// http.ListenAndServe inicia um servidor que escuta na porta especificada
	// O segundo parâmetro nil usa o DefaultServeMux (multiplexador padrão)
	// log.Fatal encerra o programa se houver erro ao iniciar o servidor
	log.Fatal(http.ListenAndServe(":5000", nil))
}
