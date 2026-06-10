package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	// We want many workers, but only one special setup should run.
	var wg sync.WaitGroup
	var once sync.Once

	workers := 5

	for i := 1; i <= workers; i++ {
		wg.Add(1)

		go func(id int) {
			defer wg.Done()
			// Run setup only one time, even if many workers ask.
			once.Do(setup)

			fmt.Println("worker", id, ": running")
		}(i)

	}
	// Wait until all workers finish.
	wg.Wait()

	fmt.Println("main: done")
}

func setup() {
	// This is the one-time setup job.
	fmt.Println("init: starting")
	time.Sleep(600 * time.Millisecond)
	fmt.Println("init: done")
}