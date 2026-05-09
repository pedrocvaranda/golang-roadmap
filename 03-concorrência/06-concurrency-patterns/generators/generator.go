// Este programa demonstra o padrão generator em concorrência.
// Generators são funções que retornam canais e iniciam goroutines para produzir valores.
// A função escrever retorna um canal receive-only (<-chan) e uma goroutine interna
// envia valores continuamente para esse canal. O código consumidor pode então receber
// valores do canal sem precisar conhecer os detalhes da produção.
package main

import (
	"fmt"  // Pacote para formatação de strings e impressão
	"time" // Pacote para delays
)

func main() {
	// Chama a função generator que retorna um canal
	canal := escrever("Olá Mundo!")
	// Recebe 10 valores do canal e imprime cada um
	for i := 0; i < 10; i++ {
		fmt.Println(<-canal)
	}
}

// escrever é uma função generator que retorna um canal receive-only.
// Inicia uma goroutine que produz valores continuamente e os envia para o canal.
// O tipo de retorno <-chan string indica que o canal só pode ser usado para receber valores.
func escrever(texto string) <-chan string {
	// Cria um canal para comunicação
	canal := make(chan string)
	// Inicia goroutine que produz valores
	go func() {
		// Loop infinito que envia valores formatados para o canal
		for {
			canal <- fmt.Sprintf("Valor recebido: %s", texto)
			time.Sleep(time.Millisecond * 500) // Delay entre envios
		}
	}()

	// Retorna o canal para o chamador
	return canal
}
