// Este programa demonstra como converter JSON de volta para estruturas de dados Go usando unmarshalling.
// O processo inverso do marshalling, onde dados JSON são desserializados
// para structs ou maps. Demonstra o uso de tags JSON especiais como "-" para
// ignorar campos durante a desserialização.
package main

import (
	"encoding/json" // Pacote para codificação/decodificação JSON
	"fmt"           // Pacote para formatação e impressão
	"log"           // Pacote para logging de erros
)

// cachorro representa um cachorro com campos que serão desserializados do JSON.
// A tag `json:"-"` no campo Raca indica que este campo deve ser ignorado
// durante unmarshalling - o valor não será definido mesmo se presente no JSON.
type cachorro struct {
	Nome  string `json:"nome"`  // Campo nome mapeado do JSON
	Raca  string `json:"-"`     // Campo raça ignorado durante unmarshalling
	Idade uint   `json:"idade"` // Campo idade mapeado do JSON
}

func main() {
	// String JSON representando um cachorro
	cachorroJSON := `{"nome": "Tyson", "raca": "Bulldog Francês", "idade": 5}`
	var c cachorro

	// Converte JSON para struct usando json.Unmarshal
	// Passa ponteiro para a struct para que possa ser modificada
	if erro := json.Unmarshal([]byte(cachorroJSON), &c); erro != nil {
		log.Fatal(erro) // Encerra programa em caso de erro
	}
	fmt.Println(c) // Imprime a struct (Raca estará vazia devido à tag "-")

	// Demonstra unmarshalling para map[string]interface{}
	// Maps são flexíveis e podem conter qualquer estrutura JSON
	cachorro2JSON := `{"nome": "Tyson", "raca": "Bulldog Francês", "idade": 5}`
	c2 := make(map[string]interface{})
	// Converte JSON para map
	if erro := json.Unmarshal([]byte(cachorro2JSON), &c2); erro != nil {
		log.Fatal(erro)
	}
	fmt.Println(c2) // Imprime o map com todos os campos
}
