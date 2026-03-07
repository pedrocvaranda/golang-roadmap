package main

import "fmt"

// O defer é utilizado para adiar a execução de uma função até que a função que a chamou termine. 
// Ele é útil para garantir que recursos sejam liberados ou para realizar ações de limpeza, mesmo que ocorra um erro durante a execução da função principal.

func func1() float64 {
	fmt.Println("Nota 1:")
	n1 := 0.0
	fmt.Scanln(&n1)
	return n1
}

func func2() float64 {
	fmt.Println("Nota 2:")
	n2 := 0.0
	fmt.Scanln(&n2)
	return n2
}

func alunoEstaAprovado(n1, n2 float64) bool {
	media := (n1 + n2) / 2
	fmt.Println("A média foi", media)
	if media >= 6 {
		fmt.Println("O aluno foi aprovado")
	} else{
		fmt.Println("O aluno não foi aprovado")
	}
	return true
}

func main() {

	n1 := func1()
	n2 := func2() // A função func2 será executada após a conclusão da função main, mesmo que ocorra um erro ou um retorno antecipado.
	defer alunoEstaAprovado(n1, n2)
	fmt.Println("Calculando a média ...")
	
}