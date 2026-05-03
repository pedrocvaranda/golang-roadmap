package main

import (
	"fmt"
	"log"
	"net/http"
	"crud/servidor"
	"github.com/gorilla/mux"
)


func main() {
	// Create - POST
	// Read - GET
	// Update - PUT
	// Delete - DELETE

	router := mux.NewRouter()
	router.HandleFunc("/usuarios", servidor.CriarUsuario).Methods(http.MethodPost) //localhost:5000/usuarios
	router.HandleFunc("/usuarios", servidor.BuscarUsuarios).Methods(http.MethodGet) //localhost:5000/usuarios
	router.HandleFunc("/usuarios/{id}", servidor.BuscarUsuario).Methods(http.MethodGet) //localhost:5000/usuarios/1
	router.HandleFunc("/usuarios/{id}", servidor.AtualizarUsuario).Methods(http.MethodPut) //localhost:5000/usuarios/1
	router.HandleFunc("/usuarios/{id}", servidor.DeletarUsuario).Methods(http.MethodDelete) //localhost:5000/usuarios/1

	fmt.Println("Escutando na porta 5000")
	log.Fatal(http.ListenAndServe(":5000", router))
}
