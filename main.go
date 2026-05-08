package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

const NUM_FILOSOFOS = 5

// estrutura do filósofo
type Filosofo struct {
	id            int
	garfoEsquerdo *sync.Mutex
	garfoDireito  *sync.Mutex
}

// canal para logs sincronizados
var logChannel = make(chan string)

// waitGroup para aguardar goroutines
var wg sync.WaitGroup

// função para enviar logs organizados
func logger() {
	for msg := range logChannel {
		fmt.Println(msg)
	}
}

// simula o filósofo pensando
func pensar(id int) {
	logChannel <- fmt.Sprintf("Filósofo %d está pensando...", id)
	time.Sleep(time.Duration(rand.Intn(1000)+500) * time.Millisecond)
}

// simula o filósofo comendo
func comer(id int) {
	logChannel <- fmt.Sprintf("Filósofo %d está COMENDO!", id)
	time.Sleep(time.Duration(rand.Intn(1000)+500) * time.Millisecond)
}

// rotina principal do filósofo
func (f Filosofo) viver() {
	defer wg.Done()

	for i := 0; i < 3; i++ {

		pensar(f.id)

		// estratégia para evitar deadlock:
		// o último filósofo pega os garfos em ordem inversa
		if f.id == NUM_FILOSOFOS-1 {

			f.garfoDireito.Lock()
			logChannel <- fmt.Sprintf("Filósofo %d pegou o garfo DIREITO", f.id)

			f.garfoEsquerdo.Lock()
			logChannel <- fmt.Sprintf("Filósofo %d pegou o garfo ESQUERDO", f.id)

		} else {

			f.garfoEsquerdo.Lock()
			logChannel <- fmt.Sprintf("Filósofo %d pegou o garfo ESQUERDO", f.id)

			f.garfoDireito.Lock()
			logChannel <- fmt.Sprintf("Filósofo %d pegou o garfo DIREITO", f.id)
		}

		comer(f.id)

		// libera os garfos
		f.garfoEsquerdo.Unlock()
		f.garfoDireito.Unlock()

		logChannel <- fmt.Sprintf("Filósofo %d liberou os garfos", f.id)
	}

	logChannel <- fmt.Sprintf("Filósofo %d terminou sua execução", f.id)
}

func main() {

	rand.Seed(time.Now().UnixNano())

	// inicia logger
	go logger()

	// criação dos garfos
	garfos := make([]sync.Mutex, NUM_FILOSOFOS)

	// criação dos filósofos
	filosofos := make([]Filosofo, NUM_FILOSOFOS)

	for i := 0; i < NUM_FILOSOFOS; i++ {

		filosofos[i] = Filosofo{
			id:            i,
			garfoEsquerdo: &garfos[i],
			garfoDireito:  &garfos[(i+1)%NUM_FILOSOFOS],
		}
	}

	// executa filósofos como goroutines
	for i := 0; i < NUM_FILOSOFOS; i++ {
		wg.Add(1)
		go filosofos[i].viver()
	}

	// aguarda finalização
	wg.Wait()

	// fecha canal de logs
	close(logChannel)

	fmt.Println("\nSimulação encerrada com sucesso.")
}
