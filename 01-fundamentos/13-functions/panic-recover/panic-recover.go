// Panic e recover são mecanismos para lidar com erros em Go.
// Panic interrompe a execução normal e inicia o unwinding da pilha de chamadas.
// Recover pode ser usado em uma função defer para recuperar do panic e continuar a execução.
package main

import (
	"fmt"
	"time"
)

// recovery é chamada via defer e tenta recuperar de um panic
func recovery() {

	if r := recover(); r != nil {
		fmt.Println("Tentativa de recuperar a execução...")
		time.Sleep(time.Second)
		fmt.Println("Recuperado com sucesso!")
		time.Sleep(2 * time.Second)
	}
}

// alunoEstaAprovado calcula a média e usa panic se a média for exatamente 6
func alunoEstaAprovado(n1, n2 float64) bool {
	defer recovery() // defer garante que recovery seja chamada mesmo se panic ocorrer

	media := (n1 + n2) / 2

	if media > 6 {
		return true
	} else if media < 6 {
		return false
	}

	panic("A MÉDIA É EXATAMENTE 6") // panic interrompe a execução e chama recovery via defer
}

func main() {
	fmt.Println(alunoEstaAprovado(6, 6))
	fmt.Println("A média foi calculada com sucesso")
}
