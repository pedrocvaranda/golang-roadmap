// Este programa demonstra o uso de sync.WaitGroup para sincronização de goroutines.
// WaitGroup permite aguardar a conclusão de um conjunto de goroutines antes de continuar
// a execução do programa principal. Aqui, duas goroutines são iniciadas e o programa
// principal aguarda ambas terminarem usando WaitGroup.Wait().
package main

import (
	"fmt"  // Pacote para formatação e impressão
	"sync" // Pacote para sincronização, incluindo WaitGroup
	"time" // Pacote para delays
)

// escrever imprime um texto 5 vezes com intervalo de 1 segundo entre cada impressão.
// Esta função será executada concorrentemente pelas goroutines.
func escrever(texto string) {
	for i := 0; i < 5; i++ {
		fmt.Println(texto)
		time.Sleep(time.Second)
	}
}

func main() {
	// Declara uma variável WaitGroup para sincronização
	var waitGroup sync.WaitGroup
	// Adiciona 2 ao contador do WaitGroup (uma para cada goroutine)
	waitGroup.Add(2)

	// Inicia primeira goroutine que executa escrever e chama Done() ao finalizar
	go func() {
		escrever("Olá mundo!")
		waitGroup.Done() // Decrementa o contador do WaitGroup
	}()
	// Inicia segunda goroutine
	go func() {
		escrever("Programando em GO!")
		waitGroup.Done() // Decrementa o contador
	}()

	// WaitGroup.Wait() bloqueia até que o contador chegue a zero
	// Ou seja, até ambas as goroutines chamarem Done()
	waitGroup.Wait()
}
