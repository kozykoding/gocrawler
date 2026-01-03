package main

import (
	"fmt"
	"net/url"
)

func (cfg *config) crawlPage(rawCurrentURL string) {
	// Ensures wg.Done() is ALWAYS called if this function runs.
	cfg.concurrencyControl <- struct{}{}
	defer func() {
		<-cfg.concurrencyControl
		cfg.wg.Done()
	}()

	// Check the limit
	cfg.mu.Lock()
	if len(cfg.pages) >= cfg.maxPages {
		cfg.mu.Unlock()
		return
	}
	cfg.mu.Unlock()

	// Stay on the same domain
	currentURL, err := url.Parse(rawCurrentURL)
	if err != nil {
		return
	}
	if cfg.baseURL.Hostname() != currentURL.Hostname() {
		return
	}

	// Normalize and check if this is the first visit
	normalized, err := normalizeURL(rawCurrentURL)
	if err != nil {
		return
	}

	if isFirst := cfg.addPageVisit(normalized); !isFirst {
		return
	}

	// Fetch the HTML
	fmt.Printf("crawling: %s\n", rawCurrentURL)
	html, err := getHTML(rawCurrentURL)
	if err != nil {
		return
	}

	// Extract all page data
	data := extractPageData(html, rawCurrentURL)

	// Update the map with the real data (thread-safe)
	cfg.mu.Lock()
	cfg.pages[normalized] = data
	cfg.mu.Unlock()

	// Recursively crawl outgoing links
	for _, nextURL := range data.OutgoingLinks {
		// Check the limit before spawning a new goroutine
		cfg.mu.Lock()
		if len(cfg.pages) >= cfg.maxPages {
			cfg.mu.Unlock()
			break // Exit the loop entirely; we are done finding new work
		}
		cfg.mu.Unlock()

		cfg.wg.Add(1)
		go cfg.crawlPage(nextURL)
	}
}

func (cfg *config) addPageVisit(normalizedURL string) (isFirst bool) {
	cfg.mu.Lock()
	defer cfg.mu.Unlock()

	// If already seen this URL, don't crawl it again
	if _, ok := cfg.pages[normalizedURL]; ok {
		return false
	}

	// Check if already at the limit before adding a new one
	if len(cfg.pages) >= cfg.maxPages {
		return false
	}

	// "Claim" the URL so other goroutines don't pick it up
	cfg.pages[normalizedURL] = PageData{}
	return true
}
