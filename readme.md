# 🍝 Jantar dos Filósofos em Go

## 📌 Descrição do Projeto

Este projeto implementa o problema clássico do **Jantar dos Filósofos**, um dos exemplos mais conhecidos de concorrência e sincronização em Sistemas Operacionais.

A implementação foi desenvolvida utilizando a linguagem Go, explorando conceitos fundamentais como:

* Concorrência
* Goroutines
* Exclusão mútua
* Mutex
* Deadlock
* Starvation
* Regiões críticas
* Comunicação entre processos

O objetivo principal é simular múltiplos processos competindo por recursos compartilhados de forma segura e organizada.

# 🧠 O Problema do Jantar dos Filósofos

O problema do Jantar dos Filósofos foi proposto por Edsger Dijkstra e representa um cenário clássico de sincronização.

Cinco filósofos estão sentados ao redor de uma mesa circular.

Entre cada filósofo existe um garfo.

Cada filósofo alterna continuamente entre:

1. Pensar
2. Pegar os garfos
3. Comer
4. Liberar os garfos

Para comer, o filósofo precisa utilizar:

* o garfo da esquerda
* o garfo da direita

Como os garfos são recursos compartilhados, apenas um filósofo pode utilizar cada garfo por vez.


# 🎯 Objetivos do Projeto

* Representar os filósofos como goroutines independentes
* Representar os garfos como recursos compartilhados
* Implementar exclusão mútua utilizando `sync.Mutex`
* Simular concorrência real
* Evitar condições de corrida
* Evitar deadlock
* Reduzir starvation
* Demonstrar conceitos de sincronização de Sistemas Operacionais

# ⚙️ Tecnologias Utilizadas

* Go
* sync.Mutex
* sync.WaitGroup
* Goroutines
* Channels
* time.Sleep


# 🧵 Concorrência em Go

## 🔹 Goroutines

As goroutines são unidades leves de execução concorrente fornecidas pela linguagem Go.

Elas funcionam de maneira semelhante às threads dos sistemas operacionais, porém possuem menor custo de criação e gerenciamento.

No projeto:

* cada filósofo foi implementado como uma goroutine
* todos executam simultaneamente
* o runtime do Go gerencia o escalonamento automaticamente

Exemplo:

```go
go filosofos[i].viver()
```


# 🔒 Exclusão Mútua

A exclusão mútua foi implementada utilizando `sync.Mutex`.

Cada garfo possui um Mutex associado.

Quando um filósofo pega um garfo:

```go
garfo.Lock()
```

O recurso fica bloqueado até ser liberado:

```go
garfo.Unlock()
```

Isso garante que dois filósofos adjacentes nunca utilizem o mesmo garfo simultaneamente.


# ⚠️ Região Crítica

A região crítica do sistema é o momento em que os filósofos tentam acessar os garfos compartilhados.

Sem proteção adequada, poderiam ocorrer:

* condições de corrida
* inconsistências
* travamentos
* conflitos de acesso

O uso de Mutex garante acesso seguro aos recursos.


# 🚫 Deadlock

## 📌 O que é Deadlock?

Deadlock ocorre quando múltiplos processos ficam bloqueados esperando indefinidamente por recursos que nunca serão liberados.

No problema clássico:

* todos os filósofos poderiam pegar o garfo esquerdo
* todos esperariam eternamente pelo garfo direito

Isso causaria um impasse total.


# ✅ Solução para Evitar Deadlock

A estratégia utilizada foi:

* os filósofos 0 a 3 pegam os garfos na ordem:

  * esquerdo → direito

* o filósofo 4 pega os garfos na ordem:

  * direito → esquerdo

Essa inversão quebra a espera circular e impede o deadlock.

Exemplo:

```go
if f.id == NUM_FILOSOFOS-1 {

    f.garfoDireito.Lock()
    f.garfoEsquerdo.Lock()

} else {

    f.garfoEsquerdo.Lock()
    f.garfoDireito.Lock()
}
```

# 🍽️ Starvation

## 📌 O que é Starvation?

Starvation ocorre quando um processo fica muito tempo sem acessar os recursos necessários.

No contexto do projeto:

* um filósofo poderia nunca conseguir comer
* seus vizinhos poderiam monopolizar os garfos

# ✅ Como o Starvation foi Reduzido

Foram utilizados:

* tempos aleatórios com `time.Sleep`
* liberação rápida dos recursos
* alternância natural entre pensar e comer

Isso reduz significativamente a possibilidade de inanição.

# 🔄 Channels e Comunicação

Foi utilizado um channel para centralizar os logs do sistema.

Objetivos:

* evitar mensagens embaralhadas
* sincronizar a saída no terminal
* melhorar visualização da concorrência

Exemplo:

```go
var logChannel = make(chan string)
```

Os eventos são enviados para o canal:

```go
logChannel <- "Filósofo 1 está comendo"
```

# 📋 Funcionamento do Sistema

Cada filósofo executa continuamente o ciclo:

1. Pensar
2. Tentar pegar os garfos
3. Comer
4. Liberar os garfos

Durante a execução, o terminal exibe mensagens indicando:

* filósofo pensando
* filósofo pegando garfos
* filósofo comendo
* filósofo liberando garfos

# 🖥️ Estrutura do Projeto

```text
jantar-dos-filosofos/
│
├── main.go
└── README.md
```

# ▶️ Como Executar

## 1. Instale o Go

Baixe em:

[https://go.dev/]

## 2. Execute o projeto

No terminal:

```bash
go run main.go
```

# 📸 Exemplo de Saída

```text
🧠 Filósofo 1 está pensando...
🍴 Filósofo 1 pegou o garfo ESQUERDO
🍴 Filósofo 1 pegou o garfo DIREITO
🍝 Filósofo 1 está COMENDO!
✅ Filósofo 1 liberou os garfos
```


# 🧩 Relação com Sistemas Operacionais

O problema do Jantar dos Filósofos representa situações reais encontradas em Sistemas Operacionais.

Exemplos:

* processos competindo por CPU
* acesso concorrente à memória
* uso compartilhado de impressoras
* acesso simultâneo a arquivos
* gerenciamento de dispositivos de entrada e saída

O projeto demonstra conceitos essenciais de:

* sincronização
* concorrência
* compartilhamento de recursos
* exclusão mútua
* prevenção de deadlock

# ✅ Conclusão

A implementação do Jantar dos Filósofos em Go permitiu aplicar conceitos fundamentais de Sistemas Operacionais e programação concorrente.

Com o uso de:

* Goroutines
* Mutex
* Channels
* WaitGroup

Foi possível criar uma simulação segura e eficiente, evitando problemas clássicos como deadlock, starvation e condições de corrida.

Além disso, o projeto demonstra como linguagens modernas como Go oferecem ferramentas poderosas para desenvolvimento concorrente.

# 👨‍💻 Autores

* Mayan
* Lyan
* Marcos
* Betânia

# 📚 Referências

TANENBAUM, Andrew S.; BOS, Herbert. Sistemas operacionais modernos. 4. ed. São Paulo: Pearson, 2016.

DIJKSTRA, Edsger W. Cooperating Sequential Processes. 1965.