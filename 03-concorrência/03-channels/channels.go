// Este programa demonstra o uso de canais (channels) para comunicação entre goroutines.
// Canais permitem enviar e receber valores entre goroutines de forma segura.
// Aqui, uma goroutine envia mensagens através de um canal, e a função main
// recebe essas mensagens usando um loop range, que automaticamente para quando o canal é fechado.
package main

import (
	"fmt"  // Pacote para formatação e impressão
	"time" // Pacote para delays
)

// escrever é uma função executada por uma goroutine que envia mensagens para um canal.
// Recebe um texto e um canal como parâmetros, envia o texto 5 vezes com delay,
// e fecha o canal ao terminar. Demonstra envio de dados através de canais.
func escrever(texto string, canal chan string) {
	// Pequeno delay inicial para simular processamento
	time.Sleep(5 * time.Millisecond)
	// Loop que envia o texto 5 vezes para o canal
	for i := 0; i < 5; i++ {
		canal <- texto          // Envia o texto para o canal
		time.Sleep(time.Second) // Delay entre envios
	}
	// Fecha o canal para indicar que não há mais dados a serem enviados
	close(canal)
}

func main() {
	// Cria um canal não-buferizado do tipo string
	canal := make(chan string)

	fmt.Println("Olá mundo!")
	// Inicia uma goroutine que executa escrever, passando o texto e o canal
	go escrever("Eu sou o Pedro Varanda!", canal)

	// Loop range que recebe mensagens do canal até que ele seja fechado
	// Quando o canal é fechado, o loop termina automaticamente
	for mensagem := range canal {
		fmt.Println(mensagem)
	}
}
