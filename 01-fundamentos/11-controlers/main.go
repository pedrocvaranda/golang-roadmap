package main

import (
	"fmt"
	"math/rand"
)

// Estruturas de controle são usadas para controlar o fluxo de execução do programa, permitindo que você tome decisões, repita blocos de código e manipule o fluxo de dados.
// As principais estruturas de controle em Go incluem:
// 1. Condicionais (if, else if, else)
// 2. Switch
// 3. Loops (for)

func main() {
	fmt.Println("Estruturas de controle:")

	// Gerar um número aleatório entre 1 e 10
	y := rand.Intn(9) + 1
	sinal := 1
	if y%2 == 1 {
		sinal = -1
	}
	// Criar um slice de números usando o sinal para determinar se são positivos ou negativos
	numero := []int{sinal * 1, sinal * 2, sinal * 3, sinal * 4, sinal * 5, sinal * 6, sinal * 7, sinal * 8, sinal * 9, sinal * 10}
	x := rand.Intn(9) + 1

	// Condicional if
	if numero[x] > 5 {
		fmt.Println("O número", numero[x], "é maior que 5")
	} else if numero[x] == 5 {
		fmt.Println("O número é igual a 5")
	} else {
		fmt.Println("O número", numero[x], "é menor que 5")
	}

	if outroNumero := numero[x]; outroNumero > 0 {
		fmt.Println("O número", outroNumero, "é maior que 0")
	} else {
		fmt.Println("O número", outroNumero, "é menor que 0")
	}
}
