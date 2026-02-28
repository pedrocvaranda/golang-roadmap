package main

import "fmt"

// Structs são tipos de dados compostos que agrupam variáveis relacionadas.
// Eles permitem criar tipos personalizados que podem conter múltiplos campos, cada um com seu próprio tipo de dado.
// Structs são úteis para organizar e representar dados complexos de forma mais estruturada.

type usuario struct {
	nome  string
	idade uint8
	endereço endereço
}

type endereço struct {
	logradouro string
	numero     float32
}

func main() {
	fmt.Println("Structs:")

	var u usuario
	u.nome = "João Carlos"
	u.idade = 17
	u.endereço = endereço{"Rua do Imperaor", 12}
	fmt.Println(u)

	endereço2 := endereço{"Br-101", 64.546}

	u2 := usuario{"", 73, endereço2}
	fmt.Println(u2)

	u3 := usuario{nome: "Não identificado", idade: 30, endereço: endereço{logradouro: "Avenida Barão do Rio Branco", numero: 100}}
	fmt.Println(u3)
}
