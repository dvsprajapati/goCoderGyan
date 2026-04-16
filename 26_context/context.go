package main

import (
	"context"
	"fmt"
)

func main() {
	// create a new conetxt
	ctx := context.Background()
	// add value to Context
	ctx = context.WithValue(ctx, "userId", 10)

	printValue(ctx)
}

func printValue(ctx context.Context) {
	// userId := ctx.Value("userId")
	if userID, ok := ctx.Value("userId").(int); ok {
		fmt.Println("UserId value:", userID)
	} else {
		fmt.Println("Value not found")
	}
}
