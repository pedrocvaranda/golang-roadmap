package main

import "fmt"

// Named return values são uma forma de nomear os valores de retorno de uma função.
// Eles são declarados na assinatura da função e podem ser usados dentro do corpo da função como variáveis normais.

func SquareAndCube(n int) (square int, cube int) {
	square = n * n
	cube = n * n * n
	return square, cube // Retorna os valores nomeados square e cube
}



func main() {
	var x int
	fmt.Println("Digite um número:")
	fmt.Scanln(&x)	

	// Exemplo de uso da função SquareAndCube
	square, cube := SquareAndCube(x)
	println("Quadrado:", square) // Output: Square: 9
	println("Cubo:", cube)     // Output: Cube: 27
}


