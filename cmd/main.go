package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	"github.com/AlexeyChudov/url-checker/pkg/checker"
	out "github.com/AlexeyChudov/url-checker/pkg/output"
	"github.com/AlexeyChudov/url-checker/pkg/pool"
)

func main() {

	args := os.Args
	if len(args) < 4 {
		log.Fatal("Usage: url-checker <input_file> output_file workers_count")
	}
	input := args[1]
	output := args[2]
	outputFile, err := os.OpenFile(output, os.O_TRUNC|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			log.Printf("file %s not exists", output)
		} else {
			log.Printf("failed to open output %v", err)
		}
	}
	defer outputFile.Close()

	workersCount, err := strconv.Atoi(args[3])
	if err != nil {
		log.Printf("failed to parse workerCount %v", err)
	}
	urls := make([]string, 0)
	err = readFromFile(input, &urls)
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	results := pool.RunPool(ctx, urls, workersCount, checker.Check)

	// results := make([]checker.UrlResult, 0)
	// for _, u := range urls {
	// 	results = append(results, checker.Check(ctx, u))
	// }
	for _, r := range results {
		out.PrintResult(outputFile, r)
	}
}

func readFromFile(fileName string, urls *[]string) error {
	file, err := os.Open(fileName)
	if err != nil {
		return fmt.Errorf("failed to open file %v", err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		*urls = append(*urls, string(scanner.Text()))
	}

	if scanner.Err() != nil {
		return fmt.Errorf("failed to read urls from file: %v", err)
	}
	return nil
}
