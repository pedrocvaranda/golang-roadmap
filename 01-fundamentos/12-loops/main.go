package main

import (
	"fmt"
	"time"
)

// Loops são usados para repetir um bloco de código enquanto uma condição for verdadeira.

func main() {
	fmt.Println("Loops em Go:")
	
	// Loop for tradicional
	for i := 0; i < 11; i += 2 {
		fmt.Printf("Incrementando i: %d\n", i)
		time.Sleep(time.Second)
	}
	fmt.Println("Fim do loop")
	fmt.Println("")
	time.Sleep(2 * time.Second)

	// Loop while (simulado com for)
	j := 0
	for {
		if j >= 5 {
			break
		}
		j++
		fmt.Printf("Incrementando j: %d\n", j)
		time.Sleep(time.Second)
	}
	fmt.Println("Fim do segundo loop")
	fmt.Println("")
	time.Sleep(2 * time.Second)
	
	// Loop for range
	nomes := [3]string{"Alice", "Bernardo", "Caroline"}
	for indice, nome := range nomes {
		fmt.Printf("Indice: %d, Nome: %s\n", (indice + 1), nome)
		time.Sleep(time.Second)
	}
	fmt.Println("Fim do terceiro loop")
	fmt.Println("")
	time.Sleep(2 * time.Second)

	// Loop for range com string
	for _, letra := range "PALAVRA" { 
		fmt.Printf("Letra: %c\n", letra)
		time.Sleep(time.Second)
	}
	fmt.Println("Fim do quarto loop")
	fmt.Println("")
	time.Sleep(2 * time.Second)

	// Loop for range com map
	usuario := map[string]string{
		"nome": "Pedro",
		"sobrenome": "Varanda",
	}
	for chave, valor := range usuario {
		fmt.Printf("Chave: %s, Valor: %s\n", chave, valor)
		time.Sleep(time.Second)
	}
	fmt.Println("Fim do quinto loop")
	fmt.Println("")
	time.Sleep(2 * time.Second)

	// Loop for range com struct
	type Pessoa struct {
		Nome string
		Sobrenome string
	}
	pessoas := []Pessoa{
		{Nome: "Alice", Sobrenome: "Silva"},
		{Nome: "Bernardo", Sobrenome: "Santos"},
		{Nome: "Caroline", Sobrenome: "Oliveira"},
	}
	for _, pessoa := range pessoas {
		fmt.Printf("Pessoa: %s %s\n", pessoa.Nome, pessoa.Sobrenome)
		time.Sleep(time.Second)
	}
}