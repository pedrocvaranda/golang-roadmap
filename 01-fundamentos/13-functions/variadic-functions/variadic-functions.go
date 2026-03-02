package main

import (
	"fmt"
)

// Variadic functions são funções que podem receber um número variável de argumentos. 
// Em Go, isso é feito usando o operador "..." antes do tipo do último parâmetro da função. 
// Dentro da função, esse parâmetro é tratado como um slice do tipo especificado.

func Message(message string, nums ...int)  {
	for _, num := range nums {
		fmt.Printf("%s: %d\n", message, num)
	}
}

func Sum(nums ...int) int {
	total := 0
	for _, num := range nums {
		total += num
	}
	fmt.Println("Total:", total)
	return total
}

func main() {
	Sum(1, 2, 3, 4, 5, 6, 7, 8, 9, 10)
	Message("Número somados", 1, 2, 3, 4, 5, 6, 7, 8, 9, 10)
}
