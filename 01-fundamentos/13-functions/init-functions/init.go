// Funções init são executadas automaticamente antes da função main em Go.
// Elas são usadas para inicializar variáveis globais, configurar o ambiente ou executar código de setup.
// Uma função init não recebe parâmetros nem retorna valores, e pode haver múltiplas por pacote.
package main

import "fmt"

var n int

func main() {
	fmt.Println(n)
}

// init é chamada automaticamente antes de main, inicializando a variável global n
func init() {
	fmt.Println("Executando a função init")
	n = 10
}
