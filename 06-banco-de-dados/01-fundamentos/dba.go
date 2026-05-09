// Este programa demonstra os fundamentos de conexão com banco de dados MySQL em Go.
// Utiliza o pacote database/sql com driver MySQL para estabelecer conexão,
// verificar se está funcionando e executar uma consulta básica.
// Demonstra conceitos importantes como defer para fechar conexões,
// tratamento de erros e uso do driver de banco de dados.
package main

import (
	"database/sql" // Pacote padrão para interação com bancos de dados
	"fmt"          // Pacote para formatação e impressão
	"log"          // Pacote para logging de erros

	_ "github.com/go-sql-driver/mysql" // Driver MySQL (import blank para registrar driver)
)

func main() {
	// String de conexão com parâmetros do MySQL
	// Formato: usuario:senha@/banco?parametros
	url := "golang:golang@/go?charset=utf8&parseTime=true&loc=Local"

	// sql.Open abre uma conexão com o banco de dados
	// Não estabelece conexão real - apenas prepara o driver
	db, erro := sql.Open("mysql", url)
	if erro != nil {
		log.Fatal(erro) // Encerra programa se não conseguir abrir conexão
	}
	// defer garante que a conexão seja fechada ao final da função
	defer db.Close()

	// db.Ping() verifica se a conexão com o banco está funcionando
	// Esta é a primeira operação que realmente conecta ao banco
	if erro = db.Ping(); erro != nil {
		log.Fatal(erro) // Encerra se não conseguir pingar o banco
	}
	fmt.Println("Conexão com o banco de dados estabelecida com sucesso!")

	// db.Query executa uma consulta SELECT e retorna linhas
	// IMPORTANTE: Sempre fechar as linhas após usar
	linhas, erro := db.Query("select * from usuarios")
	if erro != nil {
		log.Fatal(erro)
	}
	// defer garante que as linhas sejam fechadas
	defer linhas.Close()
}
