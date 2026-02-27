package auxiliar

// O pacote auxiliar é um exemplo de um pacote personalizado que pode ser importado e utilizado em outros arquivos Go. 
// Ele contém uma função PrintMessage que imprime uma mensagem no console, e também chama a função hello, que é uma função privada dentro do pacote auxiliar.

import (
	"fmt"
)

// A função hello é uma função privada, pois começa com letra minúscula, e só pode ser acessada dentro do pacote auxiliar.

func hello() { 
	fmt.Println("Hello from auxiliar package 2!")
}
