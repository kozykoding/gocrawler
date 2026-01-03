package main

import (
	"net/url"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

func getImagesFromHTML(htmlBody string, baseURL *url.URL) ([]string, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlBody))
	if err != nil {
		return nil, err
	}

	var urls []string

	// Find all <a> tags that have an href attribute
	doc.Find("img").Each(func(i int, s *goquery.Selection) {
		// Get the value of the "href" attribute
		src, exists := s.Attr("src")
		if exists {
			// Resolve the href against the baseURL
			resolvedURL, err := baseURL.Parse(src)
			if err != nil {
				// If a specific URL is malformed, we can just skip it
				return
			}
			// Add the string version of the resolved URL to our slice
			urls = append(urls, resolvedURL.String())
		}
	})

	return urls, nil
}
