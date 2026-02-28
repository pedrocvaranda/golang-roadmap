package main

import "fmt"

// Incorporação (Embedding) é um recurso em Go que permite que uma struct inclua outra struct como parte de sua definição.
// Isso é útil para reutilizar código e criar hierarquias de tipos sem a necessidade de herança tradicional.

type Pessoa struct {
	Nome      string
	Sobrenome string
	Idade     uint
	Altura    float64
}

type estudante struct {
	Pessoa    // Embedding
	Curso     string
	Matricula string
}

func main() {
	fmt.Println("Exemplo de Incorporação (Embedding) em Go")
	p1 := Pessoa{
		Nome:      "Pedro",
		Sobrenome: "Varanda",
		Idade:     17,
		Altura:    1.80}
	fmt.Println("Pessoa: ", p1)

	e1 := estudante{
		Pessoa:    p1,
		Curso:     "Engenharia de Computação",
		Matricula: "314159",
	}
	fmt.Println("Estudante: ", e1)
	fmt.Println("Nome do Estudante: ", e1.Nome)   // Acessando o campo Nome diretamente
	fmt.Println("Curso do Estudante: ", e1.Curso) // Acessando o campo Curso diretamente
}
