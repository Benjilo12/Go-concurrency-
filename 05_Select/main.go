package main

import (
	"fmt"
	"time"
)

func main() {
	// select is like a "choose fast" tool.
	// It waits for one of many things to happen.

	// We want an answer, but not forever.
	// If work is too slow, we stop waiting.

	resultch := make(chan string)

	// This is the helper worker.

	go func() {
		// Pretend the work takes a little time.

		time.Sleep(520 * time.Millisecond)

		resultch <- "worker: success"
	}()


	// This is our timer. If work is too slow, it will "ring".
	timeoutch := time.After(50 * time.Millisecond)

	select{
	case res := <-resultch:
		fmt.Println("main go result", res)

	case <- timeoutch:
		fmt.Println("main timeout happened, stop waiting")
	}

	fmt.Println("main: work is now done")
}