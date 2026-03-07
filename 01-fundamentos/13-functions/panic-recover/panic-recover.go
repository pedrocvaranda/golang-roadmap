package main

import (
	"fmt"
	"time"
)

func recovery() {
	
	if r := recover(); r != nil {
		fmt.Println("Tentativa de recuperar a execução...")
		time.Sleep(time.Second)
		fmt.Println("Recuperado com sucesso!")
		time.Sleep(2 * time.Second)
	}
}

func alunoEstaAprovado(n1, n2 float64) bool {
	defer recovery()
	
	media := (n1 + n2) / 2

	if media > 6 {
		return true
	} else if media < 6 {
		return false
	}

	panic("A MÉDIA É EXATAMENTE 6")
}

func main() {
	fmt.Println(alunoEstaAprovado(6, 6))
	fmt.Println("A média foi calculada com sucesso")
}