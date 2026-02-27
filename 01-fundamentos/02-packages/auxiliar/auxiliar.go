package auxiliar

// O pacote auxiliar é um exemplo de um pacote personalizado que pode ser importado e utilizado em outros arquivos Go. 
// Ele contém uma função PrintMessage que imprime uma mensagem no console, e também chama a função hello, que é uma função privada dentro do pacote auxiliar.

import (
	"fmt"
)

// A função PrintMessage é uma função pública, pois começa com letra maiúscula, e pode ser acessada por outros pacotes que importarem o pacote auxiliar.

func PrintMessage() { 
	fmt.Println("Hello from the auxiliar package!")
	hello()
}
