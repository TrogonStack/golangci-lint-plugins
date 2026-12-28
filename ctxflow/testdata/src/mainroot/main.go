package main

import "context"

func main() {
	_ = context.TODO()     // want `context.TODO at startup`
	_ = context.Background // want `context.Background at startup`
	ctx := context.Background()
	go func() {
		_ = context.TODO()       // want `context.TODO starts a new context`
		_ = context.Background() // want `context.Background starts a new context`
	}()
	_ = context.Background() // want `context.Background at startup`
	_ = ctx
}

func helper() {
	_ = context.Background() // want `context.Background starts a new context`
}
