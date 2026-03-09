package main

import "fmt"

type usuario struct{
	nome string
	idade int
}

func (u usuario) salvar() {
	fmt.Printf("Salvando os dados do Usuário %s no banco de dados\n", u.nome)
}

func (u *usuario) maiorDeIdade() bool {
	return u.idade >= 18
}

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