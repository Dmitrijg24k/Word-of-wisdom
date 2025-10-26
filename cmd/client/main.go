package main

import (
	"flag"
	"fmt"
	"log"
	"time"

	"word-of-wisdom/internal/client"
)

func main() {
	var (
		address = flag.String("address", "localhost:8080", "Server address")
		timeout = flag.Duration("timeout", 30*time.Second, "Connection timeout")
	)
	flag.Parse()

	cli := client.NewClient(*address, *timeout)

	fmt.Println("Connecting to server and solving challenge...")
	quote, err := cli.ConnectAndSolve()
	if err != nil {
		log.Fatalf("Failed to get quote: %v", err)
	}

	fmt.Printf("\n Word of Wisdom: %s\n", quote)
}
