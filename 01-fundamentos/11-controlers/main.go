package main

import (
	"fmt"
	"math/rand"
)

// Estruturas de controle são usadas para controlar o fluxo de execução do programa, permitindo que você tome decisões, repita blocos de código e manipule o fluxo de dados.
// As principais estruturas de controle em Go incluem:
// 1. Condicionais (if, else if, else)
// 2. Switch

func Condicionals() {
	fmt.Println("Condicionals:")

	// Gerar um número aleatório entre 1 e 10
	y := rand.Intn(9) + 1
	sinal := 1
	if y%2 == 1 {
		sinal = -1
	}

	// Criar um slice de números usando o sinal para determinar se são positivos ou negativos
	numero := []int{sinal * 1, sinal * 2, sinal * 3, sinal * 4, sinal * 5, sinal * 6, sinal * 7, sinal * 8, sinal * 9, sinal * 10}
	x := rand.Intn(9) + 1

	// Condicional if
	if numero[x] > 5 {
		fmt.Println("O número", numero[x], "é maior que 5")
	} else if numero[x] == 5 {
		fmt.Println("O número é igual a 5")
	} else {
		fmt.Println("O número", numero[x], "é menor que 5")
	}

	if outroNumero := numero[x]; outroNumero > 0 {
		fmt.Println("O número", outroNumero, "é maior que 0")
	} else {
		fmt.Println("O número", outroNumero, "é menor que 0")
	}

}

func Switch() {

	// O switch é uma estrutura de controle que permite comparar um valor com várias opções e executar um bloco de código correspondente à primeira opção que corresponder.
	// Ele é uma alternativa mais legível ao uso de múltiplos if-else para comparar o mesmo valor com diferentes casos.
	diaDaSemana := func(dia int) string {
		fmt.Println("Switch:")
		switch dia {
		case 1:
			return "Domingo"
		case 2:
			return "Segunda-feira"
		case 3:
			return "Terça-feira"
		case 4:
			return "Quarta-feira"
		case 5:
			return "Quinta-feira"
		case 6:
			return "Sexta-feira"
		case 7:
			return "Sábado"
		default:
			return "Dia inválido"
		}
	}

	// O switch também pode ser usado sem uma expressão, permitindo que você use condições mais complexas em cada caso.
	// O fallthrough é usado para continuar a execução do próximo case, mesmo que a condição não seja atendida.
	// Ele é útil quando você deseja executar o mesmo bloco de código para vários casos.
	mesDoAno := func(mes int) string {
		var mesDoAno string
		switch {
		case mes == 1:
			mesDoAno = "Janeiro"
		case mes == 2:
			mesDoAno = "Fevereiro"
		case mes == 3:
			mesDoAno = "Março"
		case mes == 4:
			mesDoAno = "Abril"
		case mes == 5:
			mesDoAno = "Maio"
		case mes == 6:
			mesDoAno = "Junho"
		case mes == 7:
			mesDoAno = "Julho"
		case mes == 8:
			mesDoAno = "Agosto"
		case mes == 9:
			mesDoAno = "Setembro"
		case mes == 10:
			mesDoAno = "Outubro"
		case mes == 11:
			mesDoAno = "Novembro"
		case mes == 12:
			mesDoAno = "Dezembro"
		default:
			return "Mês inválido"
		}

		return mesDoAno
	}

	// Gerar um número aleatório para o dia da semana e o mês do ano
	dia := rand.Intn(7) + 1
	fmt.Println(diaDaSemana(dia))
	fmt.Println(mesDoAno(rand.Intn(12) + 1))
}

func main() {
	Condicionals()
	fmt.Println("------------------------------")
	Switch()
	fmt.Println("------------------------------")

}
