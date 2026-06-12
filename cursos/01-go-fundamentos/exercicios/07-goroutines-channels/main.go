package main

import (
	"fmt"
	"sync"
	"time"
)

// Exercício 07 — goroutines e channels
// Objetivo: processar N tarefas em paralelo com pool de workers,
// coletando resultados por channel e sincronizando com WaitGroup.

type job struct {
	id int
}

type result struct {
	id     int
	output int
}

func worker(id int, jobs <-chan job, results chan<- result, wg *sync.WaitGroup) {
	defer wg.Done()
	for j := range jobs {
		time.Sleep(50 * time.Millisecond) // simula trabalho
		results <- result{id: j.id, output: j.id * j.id}
	}
}

func main() {
	const numJobs = 9
	const numWorkers = 3

	jobs := make(chan job, numJobs)
	results := make(chan result, numJobs)
	var wg sync.WaitGroup

	for w := 1; w <= numWorkers; w++ {
		wg.Add(1)
		go worker(w, jobs, results, &wg)
	}

	for i := 1; i <= numJobs; i++ {
		jobs <- job{id: i}
	}
	close(jobs)

	go func() {
		wg.Wait()
		close(results)
	}()

	for r := range results {
		fmt.Printf("job %d -> %d\n", r.id, r.output)
	}
}
