// Closures são funções que referenciam variáveis de fora do seu corpo.
// Elas "capturam" o ambiente léxico onde foram definidas, permitindo acesso a variáveis externas.
// Em Go, closures são úteis para criar funções que mantêm estado entre chamadas.
package main

import "fmt"

// closure demonstra o conceito de closure retornando uma função que acessa uma variável externa.
func closure() func() {
	texto := "Dentro da função closure"
	funcao := func() {
		fmt.Println(texto)
	}

	return funcao
}

func main() {
	texto := "Dentro da função main"
	fmt.Println(texto)

	// Chama closure() que retorna uma função anônima que acessa a variável 'texto' do escopo de closure()
	funcNova := closure()
	funcNova()
}
