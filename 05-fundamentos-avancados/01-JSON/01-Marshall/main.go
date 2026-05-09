// Este programa demonstra como converter estruturas de dados Go para JSON usando marshalling.
// O processo de marshalling transforma structs e maps em formato JSON,
// que pode ser enviado pela rede ou salvo em arquivos.
// Demonstra o uso do pacote encoding/json e tags de struct para controlar a serialização.
package main

import (
	"bytes"         // Pacote para manipulação de buffers
	"encoding/json" // Pacote para codificação/decodificação JSON
	"fmt"           // Pacote para formatação e impressão
	"log"           // Pacote para logging de erros
)

// cachorro representa um cachorro com campos que serão serializados para JSON.
// As tags `json:"nome"` controlam como os campos aparecem no JSON resultante.
// Tags são opcionais mas úteis para controlar nomes de campos no JSON.
type cachorro struct {
	Nome  string `json:"nome"`  // Campo nome com tag JSON
	Raca  string `json:"raca"`  // Campo raça com tag JSON
	Idade uint   `json:"idade"` // Campo idade com tag JSON
}

func main() {
	// Cria uma instância de cachorro com valores
	c := cachorro{"Tyson", "Bulldog Francês", 5}
	fmt.Println(c) // Imprime a struct

	// Converte a struct para JSON usando json.Marshal
	// Retorna um slice de bytes representando o JSON
	cachorroJSON, erro := json.Marshal(c)
	if erro != nil {
		log.Fatal(erro) // Encerra programa em caso de erro
	}
	// Converte bytes para buffer e imprime (mais legível)
	fmt.Println(bytes.NewBuffer(cachorroJSON))

	// Demonstra marshalling com map[string]interface{}
	// Maps também podem ser convertidos para JSON diretamente
	c2 := map[string]interface{}{
		"nome":  "Tyson",
		"raca":  "Bulldog Francês",
		"idade": 5,
	}
	// Converte o map para JSON
	cachorroJSON2, erro := json.Marshal(c2)
	if erro != nil {
		log.Fatal(erro)
	}
	// Imprime o JSON resultante
	fmt.Println(bytes.NewBuffer(cachorroJSON2))
}
