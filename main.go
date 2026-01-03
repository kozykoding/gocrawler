package main

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"sync"
)

type PageData struct {
	URL            string
	H1             string
	FirstParagraph string
	OutgoingLinks  []string
	ImageURLs      []string
}

type config struct {
	pages              map[string]PageData
	baseURL            *url.URL
	mu                 *sync.Mutex
	concurrencyControl chan struct{}
	wg                 *sync.WaitGroup
	maxPages           int
}

func main() {
	// Expected: [programName, URL, maxConcurrency, maxPages]
	if len(os.Args) < 4 {
		fmt.Println("Usage: ./crawler <URL> <maxConcurrency> <maxPages>")
		os.Exit(1)
	}

	rawBaseURL := os.Args[1]

	maxConcurrency, err := strconv.Atoi(os.Args[2])
	if err != nil {
		fmt.Printf("Error parsing maxConcurrency: %v\n", err)
		os.Exit(1)
	}

	maxPages, err := strconv.Atoi(os.Args[3])
	if err != nil {
		fmt.Printf("Error parsing maxPages: %v\n", err)
		os.Exit(1)
	}

	baseURL, err := url.Parse(rawBaseURL)
	if err != nil {
		fmt.Printf("Error parsing URL: %v\n", err)
		os.Exit(1)
	}

	cfg := &config{
		pages:              make(map[string]PageData),
		baseURL:            baseURL,
		mu:                 &sync.Mutex{},
		concurrencyControl: make(chan struct{}, maxConcurrency),
		wg:                 &sync.WaitGroup{},
		maxPages:           maxPages,
	}

	fmt.Printf("Starting crawl of: %s (Max Concurrency: %d, Max Pages: %d)\n", rawBaseURL, maxConcurrency, maxPages)

	cfg.wg.Add(1)
	go cfg.crawlPage(rawBaseURL)

	cfg.wg.Wait()

	fmt.Printf("\nCrawl complete. %d pages found.\n", len(cfg.pages))
	fmt.Println("Exporting results to report.csv...")

	// Call the CSV export
	err = writeCSVReport(cfg.pages, "report.csv")
	if err != nil {
		fmt.Printf("Error writing CSV: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Export successful!")
}
