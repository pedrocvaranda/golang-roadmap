// Métodos são funções associadas a tipos específicos (structs).
// Eles permitem definir comportamentos para tipos personalizados.
// Em Go, métodos são definidos com um receiver (tipo que recebe o método).
package main

import "fmt"

type usuario struct {
	nome  string
	idade int
}

// salvar é um método com receiver por valor (não modifica o original)
func (u usuario) salvar() {
	fmt.Printf("Salvando os dados do Usuário %s no banco de dados\n", u.nome)
}

// maiorDeIdade é um método com receiver por ponteiro (pode modificar o receiver)
func (u *usuario) maiorDeIdade() bool {
	return u.idade >= 18
}

// fazerAniversario incrementa a idade usando receiver por ponteiro
func (u *usuario) fazerAniversario() {
	u.idade++
}

func main() {
	usuario1 := usuario{"Pedro", 17}
	fmt.Println(usuario1)
	usuario1.salvar()

	usuario2 := usuario{"Rafael", 53}
	usuario2.salvar()

	maiorDeIdade := usuario2.maiorDeIdade()
	fmt.Println(maiorDeIdade)

	maiorDeIdade = usuario1.maiorDeIdade()
	fmt.Println(maiorDeIdade)
	fmt.Println("")
	usuario1.fazerAniversario()
	maiorDeIdade = usuario1.maiorDeIdade()
	fmt.Println(usuario1.idade)
	fmt.Println(maiorDeIdade)
}
