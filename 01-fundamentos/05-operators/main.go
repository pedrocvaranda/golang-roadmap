package main

import "fmt"

// Este programa demonstra o uso de diferentes tipos de operadores em Go, incluindo operadores aritméticos, de atribuição, relacionais e lógicos.

func main() {

	// Aritméticos
	soma := 1 + 2          // soma de 1 e 2
	subtracao := 5 - 3     // subtração de 5 e 3
	multiplicacao := 4 * 2 // multiplicação de 4 e 2
	divisao := 10 / 2      // divisão de 10 por 2
	modulo := 10 % 3       // resto da divisão de 10 por 3

	fmt.Println(soma, subtracao, multiplicacao, divisao, modulo)

	var numero1 int16 = 10
	var numero2 int32 = 20
	soma = int(numero1) + int(numero2) // Para realizar a soma, é necessário converter os tipos para um tipo comum (int)
	fmt.Println(soma)

	fmt.Println("")

	// Atribuição e Unários
	numero := 10              // Atribuição simples
	numero++                  // incremento
	numero += 5               // soma 5 ao número
	numero--                  // decremento
	numero -= 3               // subtrai 3 do número
	numeroNegativo := -numero // operador unário de negação
	fmt.Println(numero, numeroNegativo)

	var texto string
	if numero > 5 {
		texto = "Maior que 5"
	} else {
		texto = "Menor que 5"
	}
	fmt.Println(texto)

	a := 10 // Atribuição composta
	a += 5  // a = a + 5
	a -= 3  // a = a - 3
	a *= 2  // a = a * 2
	a /= 2  // a = a / 2
	a %= 5  // a = a % 5
	fmt.Println(a)

	fmt.Println("")

	// Relacionais
	fmt.Println(10 > 5)   // true
	fmt.Println(10 < 5)   // false
	fmt.Println(10 >= 9)  // true
	fmt.Println(10 <= 9)  // false
	fmt.Println(10 == 10) // true
	fmt.Println(10 != 5)  // true

	fmt.Println("")

	// Lógicos
	fmt.Println(true && true)  // true
	fmt.Println(true && false) // false
	fmt.Println(true || false) // true
	fmt.Println(false || true) // true
	fmt.Println(!true)         // false
	fmt.Println(!false)        // true

}
