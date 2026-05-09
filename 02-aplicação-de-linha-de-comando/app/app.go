// Este pacote contém a lógica para configurar e executar uma aplicação de linha de comando.
// Utiliza a biblioteca urfave/cli para criar uma interface CLI com comandos personalizados
// que permitem buscar endereços IP e nomes de servidores DNS para um host na internet.
// Demonstra conceitos de aplicações CLI, flags, comandos e ações em Go.
package app

import (
	"fmt" // Pacote para formatação e impressão de saída
	"log" // Pacote para logging de erros
	"net" // Pacote para operações de rede, como lookup de IPs e servidores

	"github.com/urfave/cli" // Biblioteca externa para criação de aplicações CLI
)

// Gerar cria e configura uma nova aplicação CLI com comandos e flags.
// Retorna um ponteiro para cli.App pronto para ser executado.
// Esta função demonstra como estruturar uma aplicação CLI em Go.
func Gerar() *cli.App {
	// Cria uma nova instância da aplicação CLI
	app := cli.NewApp()
	// Define o nome da aplicação
	app.Name = "Aplicação de Linha de Comando"
	// Define o uso/descrição da aplicação
	app.Usage = "Busca IPs e Nomes de Servidor na Internet"

	// Define as flags globais da aplicação
	// Neste caso, uma flag 'host' com valor padrão "github.com"
	flags := []cli.Flag{
		cli.StringFlag{
			Name:  "host",       // Nome da flag
			Value: "github.com", // Valor padrão
		},
	}

	// Define os comandos disponíveis na aplicação
	app.Commands = []cli.Command{
		{
			Name:   "ip",                    // Nome do comando
			Usage:  "Busca IPs na Internet", // Descrição do comando
			Flags:  flags,                   // Flags específicas do comando
			Action: buscarIps,               // Função a ser executada quando o comando é chamado
		},
		{
			Name:   "servidores",                  // Nome do comando
			Usage:  "Busca o nome dos servidores", // Descrição
			Flags:  flags,                         // Flags
			Action: buscarServidores,              // Função ação
		},
	}

	// Retorna a aplicação configurada
	return app
}

// buscarIps é a ação executada pelo comando "ip".
// Recebe o contexto CLI, extrai o host da flag e busca todos os endereços IP associados.
// Demonstra o uso do pacote net para lookup de IPs.
func buscarIps(c *cli.Context) {
	// Extrai o valor da flag "host" do contexto CLI
	host := c.String("host")

	// Usa net.LookupIP para buscar todos os endereços IP associados ao host
	ips, erro := net.LookupIP(host)
	if erro != nil {
		log.Fatal(erro) // Encerra o programa em caso de erro
	}

	// Itera sobre os IPs encontrados e imprime cada um
	for _, ip := range ips {
		fmt.Println(ip)
	}
}

// buscarServidores é a ação executada pelo comando "servidores".
// Recebe o contexto CLI, extrai o host e busca os registros NS (Name Servers) associados.
// Demonstra o uso do pacote net para lookup de servidores DNS.
func buscarServidores(c *cli.Context) {
	// Extrai o valor da flag "host" do contexto CLI
	host := c.String("host")

	// Usa net.LookupNS para buscar os registros de name servers do host
	servidores, erro := net.LookupNS(host)
	if erro != nil {
		log.Fatal(erro) // Encerra o programa em caso de erro
	}

	// Itera sobre os servidores encontrados e imprime o campo Host de cada um
	for _, servidor := range servidores {
		fmt.Println(servidor.Host)
	}
}
