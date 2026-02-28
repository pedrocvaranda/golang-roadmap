package main

import "fmt"

// Ponteiros são uma característica fundamental em Go que permitem que você trabalhe com referências a valores na memória.
// Um ponteiro é uma variável que armazena o endereço de memória de outra variável.
// Isso é útil para passar grandes estruturas de dados para funções sem a necessidade de copiar os dados, e para modificar o valor de uma variável dentro de uma função.

func main() {
	fmt.Println("Exemplo de Ponteiros em Go:")
	fmt.Println("")

	var x int = 10
	var y int = x
	fmt.Println(x, y) // Imprime 10 10
	x++
	fmt.Println(x, y) // Imprime 11 10, mostrando que x e y são variáveis independentes

	var z int
	var p *int
	fmt.Println(z, p) // Imprime 0 <nil>, mostrando que z é inicializado com o valor zero e p é um ponteiro nulo

	z = 100
	p = &z            // Atribuindo o endereço de z ao ponteiro p
	fmt.Println(z, p) // Imprime o valor de z e o endereço de memória armazenado em p
	fmt.Println(*p)   // Imprime o valor de z usando o ponteiro p, que é 100, desreferenciando o ponteiro p para acessar o valor de z
	z = 200
	fmt.Println(z, *p) // Imprime o valor de z e o valor apontado por p, mostrando que ambos refletem a mudança feita em z
}
