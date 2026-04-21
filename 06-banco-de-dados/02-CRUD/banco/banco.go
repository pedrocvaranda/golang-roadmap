package banco

import (
	"database/sql"
	_ "github.com/go-sql-driver/mysql"	// Importa o driver do MySQL para o pacote database/sql
)

func Conectar() (*sql.DB, error) {
	url := "golang:golang@/go?charset=utf8&parseTime=true&loc=Local"

	db, erro := sql.Open("mysql", url)
	if erro != nil {
		return nil, erro
	}
	if erro = db.Ping(); erro != nil {
		return nil, erro
	}
	return db, nil
}