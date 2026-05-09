// Este programa demonstra como criar uma aplicação de linha de comando em Go.
// Utiliza o pacote urfave/cli para estruturar comandos que permitem buscar
// endereços IP e nomes de servidores na internet para um host especificado.
// O ponto de entrada principal chama a função Gerar() do pacote app para
// configurar a aplicação CLI e executá-la com os argumentos da linha de comando.
package main

import (
	"linha-de-comando/app" // Importa o pacote app que contém a lógica da aplicação CLI
	"log"                  // Pacote para logging de erros
	"os"                   // Pacote para acesso aos argumentos da linha de comando
)

func main() {
	// Gera a aplicação CLI configurada com comandos e flags
	aplicacao := app.Gerar()
	// Executa a aplicação com os argumentos passados via linha de comando
	// Se houver erro, o programa é encerrado com log.Fatal
	if erro := aplicacao.Run(os.Args); erro != nil {
		log.Fatal(erro)
	}
}
