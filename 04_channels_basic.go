package main

import (
	"fmt"
	"time"
)

func main() {
	fmt.Println("=== Basic Channels Example ===")
	
	// Example 1: Simple unbuffered channel
	fmt.Println("\n1. Simple unbuffered channel:")
	ch := make(chan string)
	
	go func() {
		time.Sleep(500 * time.Millisecond)
		ch <- "Hello from goroutine!"
	}()
	
	// This will block until the goroutine sends data
	message := <-ch
	fmt.Printf("Received: %s\n", message)
	
	// Example 2: Sending multiple values
	fmt.Println("\n2. Sending multiple values:")
	numbers := make(chan int)
	
	go func() {
		for i := 1; i <= 5; i++ {
			numbers <- i
			fmt.Printf("Sent: %d\n", i)
			time.Sleep(100 * time.Millisecond)
		}
		close(numbers) // Important: close channel when done sending
	}()
	
	// Receive all values
	for num := range numbers {
		fmt.Printf("Received: %d\n", num)
	}
	
	fmt.Println("\nAll values received!")
}
