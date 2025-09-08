package main

import (
	"fmt"
	"time"
)

func main() {
	fmt.Println("=== Buffered vs Unbuffered Channels ===")
	
	// Example 1: Unbuffered channel (synchronous)
	fmt.Println("\n1. Unbuffered channel (synchronous):")
	unbuffered := make(chan string)
	
	go func() {
		fmt.Println("Goroutine: About to send message...")
		unbuffered <- "Hello from unbuffered!"
		fmt.Println("Goroutine: Message sent!")
	}()
	
	time.Sleep(1 * time.Second) // Wait a bit
	fmt.Println("Main: About to receive...")
	message := <-unbuffered
	fmt.Printf("Main: Received: %s\n", message)
	
	// Example 2: Buffered channel (asynchronous up to buffer size)
	fmt.Println("\n2. Buffered channel (asynchronous):")
	buffered := make(chan string, 3) // Buffer size of 3
	
	go func() {
		fmt.Println("Goroutine: Sending message 1...")
		buffered <- "Message 1"
		fmt.Println("Goroutine: Sending message 2...")
		buffered <- "Message 2"
		fmt.Println("Goroutine: Sending message 3...")
		buffered <- "Message 3"
		fmt.Println("Goroutine: All messages sent!")
	}()
	
	time.Sleep(1 * time.Second) // Wait for all sends to complete
	fmt.Println("Main: About to receive all messages...")
	
	for i := 1; i <= 3; i++ {
		message := <-buffered
		fmt.Printf("Main: Received: %s\n", message)
	}
	
	fmt.Println("\nAll examples completed!")
}
