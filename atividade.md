# Atividade de Avaliação: Threads e Container

**Valor:** 10,0 pontos

## Entregáveis
- Código-fonte
- Relatório (PDF)
- Vídeo de demonstração (máximo de 1 minuto)

## Objetivos
Ao final da atividade, o grupo deverá ser capaz de:
- Compreender as diferenças entre processos e threads;
- Implementar aplicações concorrentes;
- Utilizar mecanismos de sincronização;
- Analisar problemas clássicos de concorrência;
- Executar aplicações utilizando Docker;
- Medir e comparar o desempenho entre diferentes abordagens.

## Descrição
Cada grupo desenvolverá uma aplicação concorrente composta por:
- Um processo principal;
- Múltiplas threads;
- Recursos compartilhados;
- Mecanismos de sincronização;
- Containerização utilizando Docker.

A aplicação deverá demonstrar claramente os ganhos (ou limitações) da utilização de múltiplas threads.

### Estrutura Obrigatória
```mermaid
graph TD
    A[Usuário] --> B[Processo Principal]
    B --> C[Múltiplas Threads]
    C --> D[Recurso Compartilhado]
    D --> E[Resultado]
```

## Tecnologias
O grupo poderá escolher uma das seguintes linguagens:
- Java
- Python
- Go
- C#
- C++
- Rust

**Obrigatoriamente o projeto deverá conter:**
- `Dockerfile`
- `docker-compose.yml` (quando necessário)
- `README.md`

## Definição do Tema por Grupo
Cada grupo definirá um cenário, um recurso compartilhado e um problema clássico de concorrência. Não haverá repetição entre grupos. A escolha será feita por ordem de inscrição ou sorteio em sala.

### Cenários Disponíveis
- Sistema Bancário
- Controle de Estoque
- Aeroporto
- Hospital
- Biblioteca
- Restaurante
- Smart City
- Agricultura Inteligente
- Marketplace
- Streaming de Vídeo

### Recursos Compartilhados
Cada grupo escolherá um recurso diferente:
- Conta bancária
- Impressora
- Banco de dados
- Arquivo
- Memória
- Lista de pedidos
- Sensor
- Câmera
- Cache
- Fila

### Problemas Clássicos de Concorrência
Cada grupo escolherá um problema clássico diferente:
- Produtor–Consumidor
- Leitores–Escritores
- Jantar dos Filósofos
- Barbeiro Dorminhoco
- Exclusão Mútua
- Semáforos
- Mutex
- Monitor
- Região Crítica
- Deadlock

### Número de Threads
Cada grupo deverá utilizar **múltiplas threads**, podendo aumentar essa quantidade conforme a necessidade do projeto. No relatório deverá ser justificada a escolha da quantidade utilizada.

## Virtualização
Todos os grupos deverão criar:
- Imagem Docker;
- Container Docker;
- Documentação de execução.

## Experimentos
Executar obrigatoriamente:

- **Experimento 1:** Execução sequencial.
- **Experimento 2:** Execução concorrente (utilizando threads).
- **Experimento 3:** Execução da aplicação em ambiente Docker.
- **Experimento 4:** Carga máxima. Executar com:
  - 10 mil operações;
  - 100 mil operações;
  - 1 milhão de operações.

Registrar para cada experimento:
- Tempo de execução;
- Uso de CPU;
- Uso de memória.

## O Programa Deve Exibir
- Tempo total de execução;
- Número de threads utilizadas;
- Quantidade de operações realizadas;
- Operações por segundo;
- Uso da CPU;
- Uso da memória;
- Ocorrência (ou não) de deadlock;
- Ocorrência (ou não) de race condition.

## Relatório
O relatório deverá conter:

1. **Introdução:** Explicação dos conceitos envolvidos.
2. **Arquitetura:**
   - Diagrama da solução;
   - Fluxo da aplicação.
3. **Implementação:**
   - Estrutura do projeto;
   - Organização das classes;
   - Criação das threads;
   - Estratégia de sincronização.
4. **Docker:**
   - Dockerfile;
   - Imagem criada;
   - Container;
   - Instruções de execução.
5. **Resultados:** 
   - Comparação entre: execução sequencial, execução concorrente e execução em Docker. 
   - Utilizar tabelas e gráficos sempre que possível.
6. **Discussão:** Responder:
   - Quando vale a pena utilizar threads?
   - Quando processos são mais adequados?
   - Qual foi o principal gargalo observado?
   - Houve race condition? Como ela foi resolvida?
   - O Docker impactou o desempenho?

## Entregáveis
O grupo deverá entregar:
- Código-fonte completo;
- README com instruções de execução;
- `Dockerfile` e `docker-compose` (quando aplicável);
- Relatório em PDF;
- Vídeo de demonstração (máximo de 1 minuto), mostrando: 
  - Execução da aplicação;
  - Concorrência em funcionamento;
  - Logs;
  - Execução em Docker;
  - Resultados obtidos.

## Critérios de Avaliação

| Critério | Peso |
| :--- | :--- |
| Arquitetura | 15% |
| Implementação | 25% |
| Uso correto de Threads | 20% |
| Sincronização | 15% |
| Docker | 10% |
| Relatório | 10% |
| Demonstração | 5% |

### Desafio Extra (+1,0 ponto)
Implementar comparações entre:
- Threads × Processos;
- Execução nativa × Docker;
- Diferentes números de threads;
- Geração automática de gráficos de desempenho.

## Estratégia Anticópia
Cada grupo desenvolverá uma solução distinta, combinando:
- Um cenário de aplicação diferente;
- Um recurso compartilhado diferente;
- Um problema clássico de concorrência diferente;
- Arquitetura própria;
- Estratégia própria de sincronização;
- Linguagem de programação escolhida pelo grupo.

A avaliação priorizará a originalidade da solução, a qualidade da implementação e a capacidade de justificar as decisões de projeto durante a demonstração. Dessa forma, mesmo utilizando conceitos semelhantes, espera-se que cada grupo apresente uma solução única e tecnicamente consistente.