package main

import (
	"fmt"
	"math/rand"
)

// Mapas são coleções de pares chave-valor. Eles são semelhantes a arrays associativos ou dicionários em outras linguagens de programação.
// Em Go, os mapas são implementados como tabelas hash, o que os torna eficientes para operações de busca, inserção e exclusão.

func main() {
	fmt.Println("Mapas em Go")

	// Criando um mapa
	usuario1 := map[string]string{
		"nome":      "João",  // Chave "nome" com valor "João"
		"sobrenome": "Silva", // Chave "sobrenome" com valor "Silva"
	}
	fmt.Println("Usuário:", usuario1)

	// Acessando valores do mapa
	fmt.Println("Nome:", usuario1["nome"])

	// Adicionando um novo par chave-valor
	usuario1["email"] = "joaosilva@gmail.com"
	fmt.Println("Usuário atualizado:", usuario1)

	usuarios := map[string]map[string]string{
		"nome": {
			"primeiro": "Maria", // Chave "primeiro" com valor "Maria"
			"segundo":  "Sofia", // Chave "segundo" com valor "Sofia"
		},
		"sobrenome": {
			"sobrenome1": "Santos",   // Chave "sobrenome1" com valor "Santos"
			"sobrenome2": "Oliveira", // Chave "sobrenome2" com valor "Oliveira"
		},
		"curso": {
			"curso1": "Engenharia de Software",                // Chave "curso1" com valor "Engenharia de Software"
			"curso2": "Ciência da Computação",                 // Chave "curso2" com valor "Ciência da Computação"
			"curso3": "Sistemas de Informação",                // Chave "curso3" com valor "Sistemas de Informação"
			"curso4": "Análise e Desenvolvimento de Sistemas", // Chave "curso4" com valor "Análise e Desenvolvimento de Sistemas"
			"curso5": "Redes de Computadores",                 // Chave "curso5" com valor "Redes de Computadores"
		},
	}

	// Gerando um curso aleatório para o usuário 2
	// Passos:
	// 1. Define o slice com os valores dos cursos
	x := []string{
		usuarios["curso"]["curso1"], 
		usuarios["curso"]["curso2"], 
		usuarios["curso"]["curso3"], 
		usuarios["curso"]["curso4"], 
		usuarios["curso"]["curso5"],
	}

	// 2. Sorteia o índice aleatório
	indiceAleatorio := rand.Intn(len(x))
	indiceAleatorio2 := rand.Intn(len(x))
	indiceAleatorio3 := rand.Intn(len(x))

	// 2.1. Garante que os índices aleatórios sejam diferentes para cada usuário
	for indiceAleatorio2 == indiceAleatorio {
		indiceAleatorio2 = rand.Intn(len(x))
	}

	for indiceAleatorio3 == indiceAleatorio || indiceAleatorio3 == indiceAleatorio2 {
		indiceAleatorio3 = rand.Intn(len(x))
	}

	// 3. Obtém o nome do curso diretamente
	cursoAleatorio := x[indiceAleatorio]
	cursoAleatorio2 := x[indiceAleatorio2]
	cursoAleatorio3 := x[indiceAleatorio3]

	// 4. Exibe o resultado
	fmt.Println("Usuário 2:", usuarios["nome"]["primeiro"], usuarios["sobrenome"]["sobrenome1"], "-", cursoAleatorio)
	fmt.Println("Usuário 3:", usuarios["nome"]["segundo"], usuarios["sobrenome"]["sobrenome1"], "-", cursoAleatorio2)
	fmt.Println("Usuário 4:", usuarios["nome"]["primeiro"], usuarios["sobrenome"]["sobrenome2"], "-", cursoAleatorio3)

	delete(usuario1, "email")
	fmt.Println("Usuário após exclusão do email:", usuario1)
}
