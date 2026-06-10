package main

import (
	"fmt"
	"time"
)

func main() {
	//*unbuffered -> handshake

	//? buffered channel -> capacity -> buffer size
	//? make(chan int, 3) => means this channel can hold three value
	//?Buffered ChannelsCapacity: Greater than zero (n > 0).Behavior: Asynchronous. The sender can push up to n values into the channel without blocking, even if no receiver is active. Once full, the sender blocks.Use Case: Rate-limiting, decoupled workloads, or building semaphores.goch := make(chan int, 5) // Buffered channel with a capacity of 5

	// 2 means -> this channel can store 2 jobs without a receiver
	jobs := make(chan string, 2)

	//?Producer
	go func() {
		fmt.Println("producer: sending job-1")
		jobs <- "job-1" // goes into the buffer (buffer has space)

		fmt.Println("producer: sending job-2")
		jobs <- "jobs-2" // goes into the buffer (buffer still has space here)

		fmt.Println("producer: sending job-3 but this will wait untill consumer reads")
		jobs <- "job-3"


		fmt.Println("producer: sent all jobs")
		close(jobs)// close the sender means no more jobs left
	}()

	//consumer receives the jobs
	for job := range jobs {
		fmt.Println("consumer got", job)

		time.Sleep(300 * time.Millisecond)

		fmt.Println("consuner finished", job)
	}

	fmt.Println("main: all jobs completed")
}