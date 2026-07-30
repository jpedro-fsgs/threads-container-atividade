# 📚 Biblioteca Concorrente

Esta é uma aplicação desenvolvida em Go que simula uma biblioteca digital utilizando programação concorrente. Ela resolve o problema clássico de concorrência **Leitores-Escritores**.

## Tecnologias Utilizadas
- **Go**: Linguagem principal, utilizando goroutines e channels.
- **sync.RWMutex**: Mecanismo de sincronização para garantir que múltiplos leitores possam consultar o acervo simultaneamente, enquanto escritores (bibliotecários) têm acesso exclusivo para registrar empréstimos e devoluções.
- **Bubbletea & Lipgloss**: Bibliotecas para criação do dashboard TUI (Terminal User Interface).
- **Docker**: Containerização da aplicação.

## Estrutura do Projeto
A aplicação consiste em:
- **Processo Principal**: Inicializa o acervo, configurações e o dashboard.
- **Leitores (Goroutines)**: Múltiplas threads que buscam e consultam livros (uso de `RLock`).
- **Bibliotecários (Goroutines)**: Múltiplas threads que registram empréstimos e devoluções (uso de `Lock`).
- **Recurso Compartilhado**: Um arquivo de registro (`results/registro.log`) e o catálogo de livros em memória.

## Instruções de Execução

Você pode executar o projeto localmente com Go instalado ou via Docker.

### Via Docker (Recomendado)
A aplicação está configurada para rodar em um container Docker com suporte completo à interface interativa do terminal.

```bash
docker compose up --build
```
> Obs: Para sair do dashboard interativo, pressione `q` ou `Ctrl+C`. Os resultados serão salvos na pasta `./results`.

### Execução Local (Nativa)
Se tiver o Go instalado (versão 1.22+):

```bash
# Compilar
go build -o biblioteca ./cmd/biblioteca

# Executar com TUI interativo
./biblioteca --mode concurrent --readers 5 --writers 3 --ops 10000 --tui=true

# Executar sem TUI
./biblioteca --mode concurrent --readers 5 --writers 3 --ops 10000 --tui=false
```

## Experimentos

O projeto possui um `Makefile` configurado para rodar os 4 experimentos solicitados automaticamente:

```bash
# Experimento 1: Execução Sequencial (1 Leitor e 1 Escritor)
make exp1

# Experimento 2: Execução Concorrente (5 Leitores e 3 Escritores)
make exp2

# Experimento 3: Execução em Docker
make exp3

# Experimento 4: Carga Máxima (10.000, 100.000 e 1.000.000 de operações)
make exp4
```

## Como funciona a detecção de Deadlocks e Race Conditions
- **Deadlock**: O `InstrumentedRWMutex` implementado no projeto envolve o lock nativo do Go com um *timeout*. Se um lock demorar mais de 5 segundos para ser adquirido, ele flagra um potencial deadlock.
- **Race Condition**: Executável através da ferramenta nativa do Go: `go test -race ./...`.
