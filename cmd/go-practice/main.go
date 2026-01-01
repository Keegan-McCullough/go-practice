package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/Keegan-McCullough/go-practice/internal/analyzer"
)

func main() {
	// CLI flags
	filePath := flag.String("file", "", "Path to log file")
	level := flag.String("level", "ERROR", "Log level to count")
	flag.Parse()

	if *filePath == "" {
		log.Fatal("you must provide -file")
	}

	// Open file
	file, err := os.Open(*filePath)
	if err != nil {
		log.Fatalf("failed to open file: %v", err)
	}
	defer file.Close()

	// Analyze
	count, err := analyzer.CountByLevel(file, *level)
	if err != nil {
		log.Fatalf("analysis failed: %v", err)
	}

	fmt.Printf("Found %d %s logs\n", count, *level)
}
