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
	router.HandleFunc("/usuarios", servidor.CriarUsuario).Methods(http.MethodPost)
	router.HandleFunc("/usuarios", servidor.BuscarUsuarios).Methods(http.MethodGet)
	router.HandleFunc("/usuarios/{id}", servidor.BuscarUsuario).Methods(http.MethodGet)

	fmt.Println("Escutando na porta 5000")
	log.Fatal(http.ListenAndServe(":5000", router))
}
