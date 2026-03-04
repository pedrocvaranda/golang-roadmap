package main

import "fmt"

// Funções recursivas são funções que se chamam a si mesmas para resolver um problema.
// Elas geralmente possuem uma condição de parada para evitar chamadas infinitas.

func fibonacci(posicao uint) uint {
	if posicao <= 1 {
		return posicao
	}
	return fibonacci(posicao-1) + fibonacci(posicao-2)
}

func main() {
	fmt.Println("Funções Recursivas:")

	// Exemplo de função recursiva para calcular o número de Fibonacci
	posicao := uint(10)
	
	for i := uint(0); i <= posicao; i++ {
		fmt.Printf("Fibonacci(%d) = %d\n", i, fibonacci(i))
	}

	//Stack overflow: ocorre quando uma função recursiva é chamada muitas vezes sem atingir a condição de parada, esgotando a pilha de chamadas do programa.
	//fmt.Println(fibonacci(1000)) // Cuidado: isso pode causar um stack overflow!
}