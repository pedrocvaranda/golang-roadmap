// Este programa demonstra o padrão worker pool em concorrência.
// Worker pools consistem em múltiplas goroutines (workers) que processam tarefas
// de um canal compartilhado e enviam resultados para outro canal.
// Aqui, 4 workers calculam números de Fibonacci para posições de 0 a 44,
// distribuindo o trabalho de forma concorrente e eficiente.
package main

import "fmt" // Pacote para formatação e impressão

func main() {
	// Canal buferizado para tarefas (posições para calcular Fibonacci)
	tarefas := make(chan int, 45)
	// Canal buferizado para resultados (valores calculados)
	resultados := make(chan int, 45)

	// Inicia 4 workers (goroutines) que processarão as tarefas
	go worker(tarefas, resultados)
	go worker(tarefas, resultados)
	go worker(tarefas, resultados)
	go worker(tarefas, resultados)

	// Envia 45 tarefas (posições 0 a 44) para o canal de tarefas
	for i := 0; i < 45; i++ {
		tarefas <- i
	}
	// Fecha o canal de tarefas para indicar que não há mais trabalho
	close(tarefas)

	// Recebe e imprime os 45 resultados
	for i := 0; i < 45; i++ {
		resultado := <-resultados
		fmt.Println(resultado)
	}
}

// worker é uma função executada por cada worker no pool.
// Recebe tarefas do canal de tarefas, processa cada uma calculando Fibonacci,
// e envia o resultado para o canal de resultados.
// O loop range para automaticamente quando o canal de tarefas é fechado.
func worker(tarefas <-chan int, resultados chan<- int) {
	for numero := range tarefas {
		// Calcula Fibonacci para a posição recebida e envia resultado
		resultados <- fibonacci(numero)
	}
}

// fibonacci calcula o n-ésimo número da sequência de Fibonacci recursivamente.
// Esta é uma implementação simples mas ineficiente para demonstrar processamento.
// Em produção, seria melhor usar memoização ou iteração.
func fibonacci(posicao int) int {
	if posicao <= 1 {
		return posicao
	}
	return fibonacci(posicao-1) + fibonacci(posicao-2)
}
