package main

import (
	"fmt"
	"time"
)

func main() {
	//* Concurrency — tasks overlap in time (while A waits, B runs)
	//* Parallelism — tasks run at the exact same time (needs multiple CPUs)
	//* Go can be concurrent without being parallel

	//* Best for goroutines (I/O bound):
	//* HTTP requests, DB queries, microservices, timers

	// Avoid goroutines for: simple sequential scripts

	//* Goroutine — lightweight thread managed by Go
	// "go func()" runs a function concurrently in the background

	// record start time for measuring elapsed time
	start := time.Now()

	// goroutine A — simulates a slow API call (300ms)
	// runs in background, main does not wait for it
	go func() {
		time.Sleep(300 * time.Millisecond)
		fmt.Println("goroutine A: finished at", time.Since(start))
	}()

	// goroutine B — simulates a faster API call (150ms)
	// runs concurrently alongside goroutine A
	go func() {
		time.Sleep(150 * time.Millisecond)
		fmt.Println("goroutine B: finished at", time.Since(start))
	}()

	// main continues immediately — does not wait for A or B
	fmt.Println("main: started two goroutines at", time.Since(start))

	// main doing its own work while A and B run in background
	fmt.Println("main: doing step 1", time.Since(start))
	time.Sleep(100 * time.Millisecond) // ~100ms — B still running

	fmt.Println("main: doing step 2", time.Since(start))
	time.Sleep(100 * time.Millisecond) // ~200ms — B done, A still running

	fmt.Println("main: doing step 3", time.Since(start))
	// ~200ms — A still running (needs 300ms)

	// keep main alive so goroutines can finish
	// WARNING: if main exits, all goroutines are killed
	// in real apps use sync.WaitGroup or channels instead
	time.Sleep(500 * time.Millisecond)

	fmt.Println("main: exiting at", time.Since(start))
}