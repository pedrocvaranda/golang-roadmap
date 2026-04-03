package main

import (
	"encoding/json"
	"fmt"
	"log"
	"bytes"
)

type cachorro struct {
	Nome string `json:"nome"`
	Raca string `json:"raca"`
	Idade uint `json:"idade"`
}

func main() {
	c := cachorro{"Tyson", "Bulldog Francês", 5}
	fmt.Println(c)

	cachorroJSON, erro := json.Marshal(c)
	if erro != nil {
		log.Fatal(erro)
	}
	fmt.Println(bytes.NewBuffer(cachorroJSON))

	c2 := map[string]interface{}{
		"nome": "Tyson",
		"raca": "Bulldog Francês",
		"idade": 5,
	}
	cachorroJSON2, erro := json.Marshal(c2)
	if erro != nil {
		log.Fatal(erro)
	}
	fmt.Println(bytes.NewBuffer(cachorroJSON2))
}