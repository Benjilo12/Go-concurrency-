package main

import (
	"fmt"
	"time"
)


func main() {
	//! Channels
	// waitgroups help you to wait

	// emit -> receive -> payload

	// channels are like pipes use to send values between go routines / OR a carrier

	//one goroutine sends: ch <- value

	//* Basic Operations
	//?Send: ch <- v sends value v into channel ch.
	//?receive: v := <-ch receives a value from ch and assigns it to v
	//?close: close(ch) signals that no more values will be sent

	//*Creating a channal
	// make(chan T)

	type User struct{
		ID int
		NAME string
	}

	// carries the User values
	ch := make(chan User)


	//*worker goroutine
	go func(){
		//simulate slow work
		time.Sleep(200 * time.Millisecond)

		// Send: blocks untill main receives
		// unbuffered channel , send + receives is a handshake
		//? sending this user value into the channel
		ch <- User{ID: 100, NAME: "Sangam"}
	}()

	fmt.Println("main: waiting to receive user...")

	//?  u receives the user from the channel
	u := <-ch

	fmt.Println("main: now go user", u, u.ID, u.NAME)
}