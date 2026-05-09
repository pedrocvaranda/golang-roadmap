// Este programa demonstra o uso da declaração select para multiplexação de canais.
// Select permite aguardar operações em múltiplos canais simultaneamente,
// executando o caso correspondente ao primeiro canal que estiver pronto.
// Aqui, duas goroutines enviam mensagens em intervalos diferentes, e select
// imprime a mensagem do canal que estiver disponível primeiro.
package main

import (
	"fmt"  // Pacote para formatação e impressão
	"time" // Pacote para delays e timers
)

func main() {
	// Cria dois canais não-buferizados do tipo string
	canal1, canal2 := make(chan string), make(chan string)

	// Goroutine que envia mensagens para canal1 a cada 500ms
	go func() {
		for {
			time.Sleep(time.Millisecond * 500)
			canal1 <- "Canal 1"
		}
	}()
	// Goroutine que envia mensagens para canal2 a cada 2 segundos
	go func() {
		for {
			time.Sleep(time.Second * 2)
			canal2 <- "Canal 2"
		}
	}()

	// Loop infinito que usa select para aguardar mensagens de qualquer canal
	for {
		select {
		// Caso uma mensagem chegue no canal1, imprime-a
		case mensagem1 := <-canal1:
			fmt.Println(mensagem1)
		// Caso uma mensagem chegue no canal2, imprime-a
		case mensagem2 := <-canal2:
			fmt.Println(mensagem2)
		}
	}
}
