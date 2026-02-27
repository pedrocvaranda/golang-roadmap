package main

import "fmt"

// Variáveis são usadas para armazenar valores que podem ser alterados durante a execução do programa.
// Elas são declaradas usando a palavra-chave "var" seguida pelo nome da variável e seu tipo.
// Também é possível usar a sintaxe de declaração curta ":=" para declarar e inicializar uma variável em uma única linha.
// Constantes são valores que não podem ser alterados após serem definidos, e são declaradas usando a palavra-chave "const".
// Em Go, é possível trocar os valores de duas variáveis sem usar uma variável temporária, utilizando a sintaxe de atribuição múltipla.


func main() { 

	var name string = "Go"
	name2 := "GoLang"

	fmt.Println(name, name2)

	const pi float64 = 3.1416
	fmt.Println(pi)

	name, name2 = name2, name
	fmt.Println(name, name2)

}
