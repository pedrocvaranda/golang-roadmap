// Este programa demonstra o padrão multiplexador (multiplexer) em concorrência.
// Um multiplexador combina múltiplos canais de entrada em um único canal de saída.
// A função mux recebe dois canais, inicia uma goroutine que usa select para
// receber de qualquer um dos canais de entrada e enviar para o canal de saída.
// Isso permite consumir valores de múltiplas fontes através de um único canal.
package main

import (
	"fmt"       // Pacote para formatação e impressão
	"math/rand" // Pacote para geração de números aleatórios
	"time"      // Pacote para delays
)

func main() {
	// Cria dois generators e os multiplexa em um único canal
	canal := mux(escrever("Olá Mundo!"), escrever("Programando em Go!"))
	// Recebe 10 valores do canal multiplexado
	for i := 0; i < 10; i++ {
		fmt.Println(<-canal)
	}
}

// mux é uma função multiplexadora que combina dois canais de entrada em um de saída.
// Recebe dois canais receive-only e retorna um canal que produz valores de ambos.
// Usa select para aguardar mensagens de qualquer um dos canais de entrada.
func mux(canal1, canal2 <-chan string) <-chan string {
	// Cria o canal de saída
	canalDeSaida := make(chan string)

	// Goroutine que multiplexa os canais de entrada
	go func() {
		for {
			select {
			// Recebe de canal1 e envia para saída
			case mensagem := <-canal1:
				canalDeSaida <- mensagem
			// Recebe de canal2 e envia para saída
			case mensagem := <-canal2:
				canalDeSaida <- mensagem
			}
		}
	}()

	// Retorna o canal de saída
	return canalDeSaida
}

// escrever é uma função generator que produz valores aleatoriamente.
// Similar ao generator anterior, mas com delay aleatório entre 0-2000ms.
func escrever(texto string) <-chan string {
	canal := make(chan string)
	go func() {
		for {
			canal <- fmt.Sprintf("Valor recebido: %s", texto)
			// Delay aleatório para simular produção irregular
			time.Sleep(time.Millisecond * time.Duration(rand.Intn(2000)))
		}
	}()

	return canal
}
