// A interface vazia (interface{}) pode representar qualquer tipo em Go.
// Ela é usada quando você precisa aceitar valores de tipos desconhecidos.
// Qualquer tipo implementa implicitamente a interface vazia.
package main

import "fmt"

// generica aceita qualquer tipo via interface{}
func generica(interf interface{}) {
	fmt.Println(interf)
}

func main() {
	generica("String")
	generica(1)
	generica(true)
}
