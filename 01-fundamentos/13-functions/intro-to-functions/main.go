package main

import (
	"fmt"
)

// Funções são blocos de código reutilizáveis que realizam uma tarefa específica. 
// Elas podem receber parâmetros e retornar valores.

// Função que recebe dois números e retorna a soma
func sum(n1 int8, n2 int8) int8 {
	return n1 + n2
}

// Função que recebe dois números e retorna a soma e a subtração
func calcs(n1, n2 float64) (float64, float64) {
	sum := n1 + n2
	sub := n1 - n2
	return sum, sub
}

func main() {
	result := sum(10, 20)
	fmt.Println(result)

	var f = func(txt string) string {
		fmt.Println(txt)
		return txt
	}

	pi := 3.1415
	resultcalcs1, _ := calcs(pi, 20)
	fmt.Println(resultcalcs1)
	_, resultcalcs2 := calcs(pi, 20)
	fmt.Println(resultcalcs2)

	resultf := f("Hello World")
	fmt.Println(resultf)

}
