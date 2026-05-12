# ✏️ Golang Roadmap
 
**Roteiro prático de aprendizado de Go — do zero à produção**
 
---
 
## 🎯 O que é isso?
 
Este repositório é um **roteiro estruturado de estudos em Go**, organizado em módulos progressivos que cobrem desde a sintaxe fundamental até tópicos avançados como concorrência, testes automatizados e banco de dados.
 
Cada módulo contém exemplos executáveis, exercícios comentados e referências diretas à documentação oficial.
 
**Destaques:**
 
- 🧱 Fundamentos sólidos: tipos, structs, interfaces, goroutines
- ⚙️ Aplicações CLI completas com `urfave/cli`
- 🔄 Concorrência idiomática com goroutines, channels e `sync`
- 🧪 Testes automatizados com o pacote padrão `testing`
- 🚀 Fundamentos avançados: JSON, HTTP e HTML com Go
- 🗄️ Banco de dados com `database/sql`, `go-sql-driver/mysql` e API REST com `gorilla/mux`

---
 
## 🚀 Quick Start
 
### Pré-requisitos
 
```bash
# Instalar Go (>= 1.21)
# https://go.dev/dl/

go version  # go version go1.21+ linux/amd64
```
 
### Clonar e executar
 
```bash
git clone https://github.com/pedrocvaranda/golang-roadmap.git
cd golang-roadmap

# Executar um exemplo específico
cd 01-fundamentos/01-hello-world
go run 01-hello-world.go
```
 
---
 
## 📂 Estrutura do Projeto
 
```
golang-roadmap/
├── README.md                            # Você está aqui
├── 01-fundamentos/                      # Tipos, funções, structs, interfaces
├── 02-aplicação-de-linha-de-comando/    # CLI com urfave/cli, comandos e flags
├── 03-concorrência/                     # Goroutines, channels, sync, select
├── 04-testes-automatizados/             # testing, table-driven tests
├── 05-fundamentos-avancados/            # JSON, HTTP, HTML com Go
└── 06-banco-de-dados/                   # database/sql, MySQL, CRUD com gorilla/mux
```
 
---
 
## 📐 Módulos
 
### 01 — Fundamentos
 
Cobertura dos pilares da linguagem:
 
- Tipos primitivos e compostos (`array`, `slice`, `map`, `struct`)
- Funções, métodos e closures (anônimas, recursivas, variádicas, defer, init)
- Interfaces e polimorfismo
- Ponteiros e gerenciamento de memória
- Incorporações (`embedding`)

### 02 — Aplicação de Linha de Comando
 
Construção de CLIs reais com `urfave/cli`:
 
- Criação de aplicação CLI com `cli.NewApp()`
- Comandos com `cli.Command` (ex: `ip`, `servidores`)
- Flags tipadas com `cli.StringFlag`
- Execução via `os.Args`
- Exemplo completo: lookup de IPs e name servers

### 03 — Concorrência
 
O modelo de concorrência de Go na prática:
 
- Goroutines e o scheduler do runtime
- Channels (unbuffered, buffered)
- `select` e timeouts
- `sync.WaitGroup`
- Padrões: generators, multiplexador (fan-in), worker pool

### 04 — Testes Automatizados
 
Qualidade de código com o toolchain padrão:
 
- Testes unitários com `testing.T`
- Table-driven tests
- Subtests com `t.Run`

### 05 — Fundamentos Avançados
 
Go além do básico:
 
- JSON: marshalling e unmarshalling com `encoding/json`
- Servidor HTTP com `net/http` e handlers
- Servidor HTTP com templates HTML

### 06 — Banco de Dados
 
Persistência em Go com MySQL:
 
- Conexão com `database/sql` e driver `go-sql-driver/mysql`
- Verificação de conexão com `db.Ping()`
- CRUD completo (Create, Read, Update, Delete)
- API REST com `gorilla/mux`
- Setup do banco via SQL (`setup-banco.sql`)

---
 
## 🧪 Exemplos
 
### CLI com urfave/cli
 
```go
package main

import (
    "linha-de-comando/app"
    "log"
    "os"
)

func main() {
    aplicacao := app.Gerar()
    if erro := aplicacao.Run(os.Args); erro != nil {
        log.Fatal(erro)
    }
}
```

### Goroutine com channel
 
```go
package main
 
import "fmt"
 
func sum(s []int, c chan int) {
    total := 0
    for _, v := range s {
        total += v
    }
    c <- total
}
 
func main() {
    s := []int{7, 2, 8, -9, 4, 0}
    c := make(chan int)
 
    go sum(s[:len(s)/2], c)
    go sum(s[len(s)/2:], c)
 
    x, y := <-c, <-c
    fmt.Println(x, y, x+y)
}
```
 
### Interface e polimorfismo
 
```go
package main
 
import (
    "fmt"
    "math"
)
 
type Shape interface {
    Area() float64
}
 
type Circle struct{ Radius float64 }
type Rectangle struct{ Width, Height float64 }
 
func (c Circle) Area() float64    { return math.Pi * c.Radius * c.Radius }
func (r Rectangle) Area() float64 { return r.Width * r.Height }
 
func printArea(s Shape) {
    fmt.Printf("Area: %.2f\n", s.Area())
}
 
func main() {
    printArea(Circle{Radius: 3})
    printArea(Rectangle{Width: 4, Height: 5})
}
```
 
### Table-driven test
 
```go
package main
 
import "testing"
 
func TestAdd(t *testing.T) {
    cases := []struct {
        a, b, want int
    }{
        {1, 2, 3},
        {0, 0, 0},
        {-1, 1, 0},
    }
    for _, tc := range cases {
        got := tc.a + tc.b
        if got != tc.want {
            t.Errorf("Add(%d, %d) = %d; want %d", tc.a, tc.b, got, tc.want)
        }
    }
}
```
 
---
 
## 👨‍🔬 Sobre o Autor
 
**Pedro Coutinho Varanda**
 
- 🥇 **#1 Brasil** — Olimpíada Nacional de Astronomia (OBA 2025, Nota Perfeita)
- 🥈 **#2 Brasil** — OBA 2023
- 🥉 **#3 Brasil** — OBA 2024
- 🎯 **3× Selecionado** — International Olympiad on Astronomy and Astrophysics (IOAA)
- 🥇 **4× Ouro** — Competição Canguru de Matemática (2022–2025)

ML/AI enthusiast | Rio de Janeiro, Brasil 🇧🇷
 
[GitHub](https://github.com/pedrocvaranda) • [ORCID](https://orcid.org/0009-0004-5199-1745) • [Email](mailto:pedrocvaranda@gmail.com)
 
---
 
## 🤝 Contribuindo
 
Contribuições são bem-vindas! Sinta-se livre para abrir um Pull Request.
 
1. Faça um fork do repositório
2. Crie sua branch (`git checkout -b feature/NovoModulo`)
3. Commit suas alterações (`git commit -m 'Add: módulo de HTTP servers'`)
4. Push para a branch (`git push origin feature/NovoModulo`)
5. Abra um Pull Request

---
 
## 📝 Licença
 
Este projeto está licenciado sob a MIT License — veja o arquivo [LICENSE](LICENSE) para detalhes.
 
---
 
## 🔗 Projetos Relacionados
 
- [Varandian Optics Simulator](https://github.com/pedrocvaranda/varadian-optics-simulator) — Visualização 2D de propagação de luz em espaços curvos
- [Cash Allocation Model](https://github.com/pedrocvaranda/modelo_alocacao_caixa) — Otimizador financeiro baseado em ML

---

[![DOI](https://img.shields.io/badge/DOI-10.5281%2Fzenodo.18529639-blue?style=flat&logo=doi)](https://doi.org/10.5281/zenodo.20099794)
[![Go](https://img.shields.io/badge/Go-1.21+-00ADD8.svg)](https://go.dev)
[![Status](https://img.shields.io/badge/Status-Active-success.svg)](https://github.com/pedrocvaranda/golang-roadmap)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)