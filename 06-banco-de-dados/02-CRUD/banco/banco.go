// Este pacote fornece funções utilitárias para conexão com o banco de dados.
// Centraliza a lógica de conexão MySQL, facilitando reutilização e manutenção.
// Demonstra boas práticas como retornar erros em vez de usar log.Fatal,
// permitindo que o código chamador decida como tratar falhas de conexão.
package banco

import (
	"database/sql" // Pacote padrão para bancos de dados

	_ "github.com/go-sql-driver/mysql" // Driver MySQL (import blank registra o driver)
)

// Conectar estabelece uma conexão com o banco de dados MySQL.
// Retorna um ponteiro para sql.DB e um erro (se houver).
// Esta função encapsula a configuração da conexão e validação,
// seguindo o padrão de funções que retornam (result, error).
func Conectar() (*sql.DB, error) {
	// String de conexão com parâmetros MySQL
	// Inclui charset, parseTime para datas e localização
	url := "golang:golang@/go?charset=utf8&parseTime=true&loc=Local"

	// sql.Open prepara a conexão mas não conecta imediatamente
	db, erro := sql.Open("mysql", url)
	if erro != nil {
		return nil, erro // Retorna erro se não conseguir abrir
	}

	// db.Ping() estabelece conexão real e verifica se está funcionando
	if erro = db.Ping(); erro != nil {
		return nil, erro // Retorna erro se ping falhar
	}

	// Retorna conexão válida e nil para erro
	return db, nil
}
