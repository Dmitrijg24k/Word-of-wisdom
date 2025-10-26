package main

import (
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"

	"word-of-wisdom/internal/pkg/config"
	"word-of-wisdom/internal/server"
)

func main() {
	var (
		configPath    string
		maxConcurrent int
	)
	flag.StringVar(&configPath, "config", "config/config.json", "Path to config file")
	flag.IntVar(&maxConcurrent, "max-connections", 10000, "Maximum concurrent connections")
	flag.Parse()

	cfg, err := config.Load(configPath)
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	srv := server.NewServer(cfg, maxConcurrent)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigChan
		log.Println("Shutdown signal received, initiating graceful shutdown...")
		srv.Shutdown()
	}()

	log.Println("Starting Word of Wisdom server...")

	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
