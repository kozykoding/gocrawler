package main

import "net/url"

type PageData struct {
	URL            string
	H1             string
	FirstParagraph string
	OutgoingLinks  []string
	ImageURLs      []string
}

func extractPageData(html, pageURL string) PageData {
	// 1. Parse the pageURL string into a *url.URL struct
	baseURL, err := url.Parse(pageURL)
	if err != nil {
		// If the base URL is invalid, return an empty PageData
		return PageData{}
	}

	// 2. Call your existing functions
	h1 := getH1FromHTML(html)
	p := getFirstParagraphFromHTML(html)

	// These return ([]string, error)
	links, _ := getURLsFromHTML(html, baseURL)
	imgs, _ := getImagesFromHTML(html, baseURL)

	// 3. Return the populated struct
	return PageData{
		URL:            pageURL,
		H1:             h1,
		FirstParagraph: p,
		OutgoingLinks:  links,
		ImageURLs:      imgs,
	}
}
