// Este programa demonstra o conceito de goroutines em Go.
// Goroutines são funções que executam concorrentemente com outras funções.
// Aqui, criamos uma goroutine que imprime "Olá mundo!" enquanto a função main
// imprime "Programando em GO!". O programa usa time.Sleep para aguardar a conclusão
// e a função escrever inclui um timeout para evitar execução infinita.
package main

import (
	"fmt"  // Pacote para formatação e impressão
	"time" // Pacote para manipulação de tempo e delays
)

func main() {
	// Inicia uma goroutine que executa a função escrever com "Olá mundo!"
	// A palavra-chave 'go' cria uma nova goroutine que roda concorrentemente
	go escrever("Olá mundo!")
	// A função main continua executando e chama escrever sem 'go'
	escrever("Programando em GO!")
	// Aguarda 2 segundos para permitir que as goroutines terminem
	// Sem isso, o programa poderia encerrar antes das goroutines completarem
	time.Sleep(2 * time.Second)
}

// escrever é uma função que imprime um texto repetidamente com um delay.
// Inclui um mecanismo de timeout usando select para evitar loop infinito.
// Demonstra o uso de select para multiplexação de canais.
func escrever(texto string) {
	// Cria um canal que envia um sinal após 10 segundos
	timeout := time.After(10 * time.Second)

	// Loop infinito que será interrompido pelo timeout
	for {
		select {
		// Caso o timeout seja atingido, retorna da função
		case <-timeout:
			return
		// Caso padrão: imprime o texto e aguarda 1 segundo
		default:
			fmt.Println(texto)
			time.Sleep(time.Second)
		}
	}
}
