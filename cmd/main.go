package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/google/uuid"

	"rest-connector-prototype/internal/connector"
	"rest-connector-prototype/internal/mock"
)

func main() {
	// Parse command line flags
	configPath := flag.String("config", "", "Path to configuration file (required)")
	jobID := flag.String("job-id", "", "Job ID (optional, auto-generated if not provided)")
	verbose := flag.Bool("verbose", false, "Enable verbose logging")
	mockServer := flag.Bool("mock-server", false, "Start mock API server instead of running connector")
	mockAddr := flag.String("mock-addr", ":8080", "Mock server address")

	flag.Parse()

	// Configure logging
	if *verbose {
		log.SetFlags(log.LstdFlags | log.Lshortfile)
	} else {
		log.SetFlags(log.LstdFlags)
	}

	// Mock server mode
	if *mockServer {
		log.Println("Starting in mock server mode")
		server := mock.NewServer(*mockAddr)
		if err := server.Start(); err != nil {
			log.Fatalf("Mock server failed: %v", err)
		}
		return
	}

	// Validate config path
	if *configPath == "" {
		flag.Usage()
		log.Fatal("Error: --config flag is required")
	}

	// Load configuration
	log.Printf("Loading configuration from: %s", *configPath)
	config, err := connector.LoadConfig(*configPath)
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Set or generate job ID
	if *jobID != "" {
		config.JobID = *jobID
	} else if config.JobID == "" {
		config.JobID = uuid.New().String()
	}

	log.Printf("Job ID: %s", config.JobID)
	log.Printf("Operation: %s", config.Operation)
	log.Printf("Base URL: %s", config.BaseURL)
	log.Printf("Auth Type: %s", config.Auth.Type)

	// Create connector
	conn, err := connector.NewConnector(config)
	if err != nil {
		log.Fatalf("Failed to create connector: %v", err)
	}
	defer conn.Close()

	// Run connector
	log.Println("Starting connector operation...")
	if err := conn.Run(); err != nil {
		log.Fatalf("Connector operation failed: %v", err)
	}

	log.Println("✓ Operation completed successfully")
}

func init() {
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "REST API Connector Prototype\n\n")
		fmt.Fprintf(os.Stderr, "Usage:\n")
		fmt.Fprintf(os.Stderr, "  %s [flags]\n\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Flags:\n")
		flag.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nExamples:\n")
		fmt.Fprintf(os.Stderr, "  # Start mock API server\n")
		fmt.Fprintf(os.Stderr, "  %s --mock-server\n\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  # Run extract operation\n")
		fmt.Fprintf(os.Stderr, "  %s --config configs/extract-oauth.yaml\n\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  # Run load operation with custom job ID\n")
		fmt.Fprintf(os.Stderr, "  %s --config configs/load-bearer.yaml --job-id my-job-123\n\n", os.Args[0])
	}
}
