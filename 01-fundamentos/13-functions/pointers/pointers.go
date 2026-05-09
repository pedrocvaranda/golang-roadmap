// Ponteiros permitem passar referências a variáveis para funções, permitindo modificar o valor original.
// Em Go, funções recebem cópias dos argumentos por padrão; ponteiros permitem alterar o valor na memória original.
package main

import "fmt"

// inverterSinal recebe um ponteiro para int e inverte o sinal do valor apontado
func inverterSinal(numero *int) int {
	*numero = *numero * -1 // Desreferencia o ponteiro para modificar o valor original
	return *numero
}

func main() {
	numero := 20
	fmt.Println(numero)
	numeroInvertido := inverterSinal(&numero) // Passa o endereço de numero
	fmt.Println(numeroInvertido)
}
