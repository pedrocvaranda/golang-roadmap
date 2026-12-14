# Golang Roadmap

**Roteiro prático de aprendizado de Go — do zero à produção**

---

## O que é isso?

Este repositório é um **roteiro estruturado de estudos em Go**, organizado em módulos progressivos que cobrem desde a sintaxe fundamental até tópicos avançados como concorrência, testes automatizados e banco de dados.

Cada módulo contém exemplos executáveis, exercícios comentados e referências diretas à documentação oficial.

**Destaques:**

- **Fundamentos sólidos** — tipos, structs, interfaces, goroutines
- **Aplicações CLI completas** — com `os`, `flag`
- **Concorrência idiomática** — goroutines, channels e `sync`
- **Testes automatizados** — com o pacote padrão `testing`
- **Fundamentos avançados** — generics, reflection, context
- **Banco de dados** — com `database/sql` e `mysql`

---

## Quick Start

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
cd 01-fundamentos
go run main.go
```

---

## Estrutura do Projeto

```text
golang-roadmap/
├── README.md                            # Você está aqui
├── 01-fundamentos/                      # Tipos, funções, structs, interfaces
├── 02-aplicação-de-linha-de-comando/    # CLI com flag, os.Args, cobra
├── 03-concorrência/                     # Goroutines, channels, sync, select
├── 04-testes-automatizados/             # testing, table-driven tests, benchmarks
├── 05-fundamentos-avancados/            # Generics, reflection, context, embed
└── 06-banco-de-dados/                   # database/sql, pgx, GORM, migrations
```

---

## Módulos

### 01 — Fundamentos

Cobertura dos pilares da linguagem:

- Tipos primitivos e compostos (`array`, `slice`, `map`, `struct`)
- Funções, métodos e closures
- Interfaces e polimorfismo
- Tratamento de erros idiomático (`error`, `errors.As`, `errors.Is`)
- Ponteiros e gerenciamento de memória

### 02 — Aplicação de Linha de Comando

Construção de CLIs reais:

- Parsing de argumentos com `flag` e `os.Args`
- Subcomandos e flags tipadas
- Integração com variáveis de ambiente
- Exemplo completo: ferramenta CLI funcional

### 03 — Concorrência

O modelo de concorrência de Go na prática:

- Goroutines e o scheduler do runtime
- Channels (unbuffered, buffered, direcional)
- `select`, `done channels` e timeouts
- `sync.Mutex`, `sync.WaitGroup`, `sync.Once`
- Padrões: pipeline, fan-out/fan-in, worker pool

### 04 — Testes Automatizados

Qualidade de código com o toolchain padrão:

- Testes unitários com `testing.T`
- Table-driven tests
- Subtests e `t.Run`
- Benchmarks com `testing.B`
- Cobertura de código com `go test -cover`

### 05 — Fundamentos Avançados

Go além do básico:

- Generics (type parameters, constraints)
- Reflection com `reflect`
- Context: cancelamento e deadlines
- `embed` e `io/fs`
- Build tags e geração de código (`go generate`)

### 06 — Banco de Dados

Persistência em Go:

- `database/sql` e drivers nativos
- PostgreSQL com `pgx`
- ORM com GORM
- Migrations com `golang-migrate`
- Transações e prepared statements

---

## Exemplos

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

## Sobre o Autor

**Pedro Coutinho Varanda** — Futuro estudante de Matemática Aplicada na **FGV EMAp** (admissão em 2º lugar, bolsa integral, início em 2027), com foco em finanças quantitativas, machine learning e simulações de Monte Carlo. Autor de *Varandian Optics: A Non-Euclidean Formulation of Light Propagation*.

### Destaques em Olimpíadas
- **IYMC 2026:** Medalha de Prata — **#2 no Brasil** (Top 2% global)
- **IOAA:** 4x Selecionado para a seleção nacional brasileira de Astronomia e Astrofísica
- **OBA 2025:** Medalha de Ouro — **#1 no Brasil** (Nota perfeita) *(também #2 no Brasil em 2023 e #3 em 2024)*
- **Canguru de Matemática:** 4x Ouro consecutivo (2022–2025) e Prata (2026)

📍 Rio de Janeiro, Brasil

[GitHub](https://github.com/pedrocvaranda) • [ORCID](https://orcid.org/0009-0004-5199-1745) • [Email](mailto:pedrocvaranda@gmail.com)

---

## Contribuindo

Contribuições são bem-vindas! Sinta-se livre para abrir um Pull Request.

1. Faça um fork do repositório
2. Crie sua branch (`git checkout -b feature/NovoModulo`)
3. Commit suas alterações (`git commit -m 'Add: módulo de HTTP servers'`)
4. Push para a branch (`git push origin feature/NovoModulo`)
5. Abra um Pull Request

---

## Projetos Relacionados

- [Varandian Optics Simulator](https://github.com/pedrocvaranda/varadian-optics-simulator) — Visualização 2D de propagação de luz em espaços curvos
- [Cash Allocation Model](https://github.com/pedrocvaranda/modelo_alocacao_caixa) — Otimizador financeiro baseado em ML

---

## Licença

Este projeto está licenciado sob a MIT License — veja o arquivo [LICENSE](LICENSE) para detalhes.

---

[![DOI](https://img.shields.io/badge/DOI-10.5281%2Fzenodo.20099794-blue?style=flat&logo=doi)](https://doi.org/10.5281/zenodo.20099794) [![Go](https://img.shields.io/badge/Go-1.21+-00ADD8.svg)](https://go.dev) [![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE) [![Status](https://img.shields.io/badge/Status-Active-success.svg)](https://github.com/pedrocvaranda/golang-roadmap)
