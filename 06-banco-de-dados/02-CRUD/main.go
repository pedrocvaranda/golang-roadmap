// Este programa implementa uma API REST completa com operações CRUD para usuários.
// Utiliza o framework Gorilla Mux para roteamento HTTP avançado, permitindo
// definir rotas com parâmetros e métodos HTTP específicos.
// Demonstra como estruturar uma API RESTful em Go com handlers separados
// para cada operação CRUD (Create, Read, Update, Delete).
package main

import (
	"crud/servidor" // Pacote local com handlers da API
	"fmt"           // Pacote para formatação e impressão
	"log"           // Pacote para logging
	"net/http"      // Pacote para servidor HTTP

	"github.com/gorilla/mux" // Framework de roteamento HTTP
)

func main() {
	// Comentários sobre operações CRUD:
	// Create - POST (criar novo recurso)
	// Read - GET (ler/buscar recursos)
	// Update - PUT (atualizar recurso existente)
	// Delete - DELETE (remover recurso)

	// Cria uma nova instância do router do Gorilla Mux
	router := mux.NewRouter()

	// Define rotas para operações CRUD de usuários
	// Cada rota associa um método HTTP e padrão URL a um handler específico

	// POST /usuarios - Criar novo usuário
	router.HandleFunc("/usuarios", servidor.CriarUsuario).Methods(http.MethodPost)

	// GET /usuarios - Buscar todos os usuários
	router.HandleFunc("/usuarios", servidor.BuscarUsuarios).Methods(http.MethodGet)

	// GET /usuarios/{id} - Buscar usuário específico por ID
	// {id} é um parâmetro de caminho que pode ser extraído no handler
	router.HandleFunc("/usuarios/{id}", servidor.BuscarUsuario).Methods(http.MethodGet)

	// PUT /usuarios/{id} - Atualizar usuário específico
	router.HandleFunc("/usuarios/{id}", servidor.AtualizarUsuario).Methods(http.MethodPut)

	// DELETE /usuarios/{id} - Deletar usuário específico
	router.HandleFunc("/usuarios/{id}", servidor.DeletarUsuario).Methods(http.MethodDelete)

	fmt.Println("Escutando na porta 5000")
	// Inicia o servidor HTTP na porta 5000 usando o router configurado
	log.Fatal(http.ListenAndServe(":5000", router))
}
