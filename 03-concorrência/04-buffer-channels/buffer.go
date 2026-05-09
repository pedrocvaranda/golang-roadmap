// Este programa demonstra o uso de canais buferizados (buffered channels) em Go.
// Canais buferizados permitem armazenar um número limitado de valores sem que uma
// goroutine precis bloquear imediatamente. Aqui, criamos um canal com capacidade 2,
// enviamos duas mensagens e as recebemos, mostrando que operações em canais buferizados
// só bloqueiam quando o buffer está cheio (envio) ou vazio (recebimento).
package main

import "fmt" // Pacote para formatação e impressão

func main() {
	// Cria um canal buferizado do tipo string com capacidade 2
	// Canais buferizados permitem enviar valores sem bloquear até que o buffer esteja cheio
	canal := make(chan string, 2)

	// Envia primeira mensagem para o canal (não bloqueia pois buffer não está cheio)
	canal <- "Olá Mundo!"
	// Envia segunda mensagem (ainda não bloqueia)
	canal <- "Eu sou o Pedro Varanda!"

	// Recebe primeira mensagem do canal
	mensagem := <-canal
	// Recebe segunda mensagem
	mensagem2 := <-canal

	// Imprime ambas as mensagens
	fmt.Println(mensagem, mensagem2)
}
