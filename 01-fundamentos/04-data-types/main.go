package main

import "fmt"

// Em Go, existem vários tipos de dados primitivos, cada um com suas próprias características e usos.
// Aqui estão os principais tipos de dados primitivos em Go:

func main() {
	int8, int16, int32, int64 := 1, 2, 3, 4                    // Inteiros com sinal: 8, 16, 32 e 64 bits
	uint8, uint16, uint32, uint64 := 1, 2, 3, 4                // Inteiros sem sinal: 8, 16, 32 e 64 bits
	float32, float64 := 1.5, 2.5                               // Números de ponto flutuante: precisão simples e dupla
	complex64, complex128 := 1+2i, (3+4i)*(3+4i)*(3+4i)*(3+4i) // Números complexos: 64 e 128 bits
	rune := 'a'                                                // Alias para int32, representa código Unicode
	byte := byte(255)                                          // Alias para uint8
	bool := true                                               // Tipo booleano: true ou false

	fmt.Println("int8:", int8, "int16:", int16, "int32:", int32, "int64:", int64)
	fmt.Println("uint8:", uint8, "uint16:", uint16, "uint32:", uint32, "uint64:", uint64)
	fmt.Println("float32:", float32, "float64:", float64)
	fmt.Println("complex64:", complex64, "complex128:", complex128)
	fmt.Println("rune:", rune)
	fmt.Println("byte:", byte)
	fmt.Println("bool:", bool)

	var str string = "" // String vazia, representa uma string sem caracteres
	fmt.Println("String vazia:", str)

	var zeroValue int // Variável zeroValue do tipo int, inicializada com o valor zero (0)
	fmt.Println("Valor zero de int:", zeroValue)

	var errorValue error // Variável errorValue do tipo error, inicializada com o valor zero (nil)
	fmt.Println("Valor zero de error:", errorValue)

}
