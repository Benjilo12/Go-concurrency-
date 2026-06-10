package main

import (
	"context"
	"fmt"
	"time"
)

func main() {
	// struck  ?
	// too long -> DB
	//context.context
	//context.done

	ctx, cancel := context.WithTimeout(context.Background(), 450 * time.Millisecond)

	defer cancel()

	go slowWork(ctx)

	// main waits until context ends
	<-ctx.Done()

	fmt.Println("main:  context ended", ctx.Err())
	fmt.Println("main: exit")
}

func slowWork(ctx context.Context){
	select{
	case <-time.After(700 * time.Millisecond):
	return


	case <-ctx.Done():
	return
	}
	
}