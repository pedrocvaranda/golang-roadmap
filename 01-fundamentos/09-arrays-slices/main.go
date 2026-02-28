package main

import (
	"fmt"
)

// Arrays e Slices são estruturas de dados fundamentais em Go para armazenar coleções de elementos.
// Arrays são de tamanho fixo e armazenam elementos do mesmo tipo. O tamanho do array é parte de seu tipo.

func main() {
	fmt.Println("Exemplo de Arrays em Go:")
	fmt.Println("")

	// Arrays

	var array1 [5]int                                                    // Array de inteiros com tamanho 5
	array2 := [5]string{"Go,", "Python,", "Java,", "C++,", "JavaScript"} // Array de strings com tamanho 5
	array3 := [...]float32{2.18, 3.14159, -1}                            // Array de float32 com tamanho inferido pelo compilador

	// Atribuindo valores ao array usando o índice i

	for i := range array1 {
		array1[i] = 10 * i
	}

	fmt.Println("array1:", array1)
	fmt.Println("array2:", array2)
	fmt.Println("array3:", array3)

	fmt.Println("")
	fmt.Println("------------------------------")
	fmt.Println("")

	// Slices

	fmt.Println("Exemplo de Slices em Go:")
	fmt.Println("")

	slice := []int{} // Slice de inteiros, tamanho dinâmico

	a, b := 0, 1

	// Gerando os primeiros 10 números da sequência de Fibonacci e armazenando em um slice
	for y := 0; y < 8; y++ {

		for i := (y*10 + 10); i < (y*10 + 20); i++ { // Gerando os próximos 10 números da sequência de Fibonacci
			slice = append(slice, a)
			a, b = b, a+b
		}
		fmt.Println(slice) // Imprime os 10 números da sequência de Fibonacci gerados

		a, b = slice[8]+slice[9], slice[8]+2*slice[9] // Resetando os valores de a e b para gerar a sequência novamente

		slice = []int{} // Resetando o slice para gerar os próximos 10 números da sequência de Fibonacci

	}
	fmt.Println("")

	slice2 := array2[1:4] // Criando um slice a partir do array2, pegando os elementos a partir do índice 1
	fmt.Println("slice2:", slice2)

	array2[2] = "C#," // Modificando o array2 para mostrar que o slice2 reflete essa mudança
	fmt.Println("array2 modificado:", array2)
	fmt.Println("slice2 após modificação do array2:", slice2) // O slice2 reflete a mudança feita no array2

	fmt.Println("")
	fmt.Println("------------------------------")
	fmt.Println("")

	// Arrays Internos
	slice3 := make([]float32, 10, 11) // Criando um slice de float32 com tamanho 10 e capacidade 11 usando a função make
	fmt.Println("slice3:", slice3)
	fmt.Println("Tamanho de slice3:", len(slice3))    // Imprime o tamanho do slice3
	fmt.Println("Capacidade de slice3:", cap(slice3)) // Imprime a capacidade do slice3

	fmt.Println("")

	slice3 = append(slice3, 1.0) // Adicionando um elemento ao slice3, o que aumenta seu tamanho para 11
	slice3 = append(slice3, 2.0) // Adicionando outro elemento ao slice3, o que pode aumentar sua capacidade se necessário
	fmt.Println("slice3 após append:", slice3)
	fmt.Println("Tamanho de slice3 após append:", len(slice3))    // Imprime o novo tamanho do slice3
	fmt.Println("Capacidade de slice3 após append:", cap(slice3)) // Imprime a capacidade do slice3 após o append, que pode ter sido aumentada

	fmt.Println("")

	slice4 := make([]float32, 5) // Criando um slice de float32 com tamanho 5 e capacidade 5 usando a função make
	fmt.Println("slice4:", slice4)
	fmt.Println("Tamanho de slice4:", len(slice4))    // Imprime o tamanho do slice4
	fmt.Println("Capacidade de slice4:", cap(slice4)) // Imprime a capacidade do slice4

	slice4 = append(slice4, 1.0)                                  // Adicionando um elemento ao slice4, o que aumenta seu tamanho para 6 e pode aumentar sua capacidade
	fmt.Println("Tamanho de slice4 após append:", len(slice4))    // Imprime o novo tamanho do slice4
	fmt.Println("Capacidade de slice4 após append:", cap(slice4)) // Imprime a capacidade do slice4 após o append, que pode ter sido aumentada
}
