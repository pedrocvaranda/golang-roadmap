package main

// Em Go, os pacotes são uma forma de organizar e reutilizar código. 
// Um pacote é um diretório que contém arquivos Go, e cada arquivo Go dentro desse diretório pertence ao mesmo pacote. 
// Os pacotes permitem que você divida seu código em partes menores e mais gerenciáveis, facilitando a manutenção e a colaboração em projetos maiores. 
// Além disso, os pacotes também ajudam a evitar conflitos de nomes, pois cada pacote tem seu próprio namespace.

import (
	"fmt"
	"modulo/auxiliar"

	"github.com/badoux/checkmail"
)

// Para usar um pacote em Go, você precisa importá-lo usando a palavra-chave "import". 
// Você pode importar pacotes padrão da biblioteca Go, pacotes de terceiros ou pacotes que você mesmo criou. 
// Depois de importar um pacote, você pode acessar suas funções, tipos e variáveis usando a sintaxe "pacote.nome".

func main() { 
	fmt.Println("Hello, World!")
	auxiliar.PrintMessage()

	erro := checkmail.ValidateFormat("pedrocvaranda@gmail.com")

// A função "ValidateFormat" do pacote "checkmail" é usada para validar o formato de um endereço de e-mail. 
// Ela retorna um erro se o formato do e-mail for inválido, ou nil se o formato for válido. 
// No exemplo acima, estamos validando o formato do e-mail "

	if erro != nil { 
		fmt.Println("Erro:", erro)
	} else {
		fmt.Println("Email válido")
	}
}
