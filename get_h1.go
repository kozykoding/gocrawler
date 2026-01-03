package main

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
)

func getH1FromHTML(html string) string {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return ""
	}

	// Try to find p inside h1
	res := doc.Find("h1").First()

	// 2. If res is empty, return empty string
	if res.Length() == 0 {
		return ""
	}

	return strings.TrimSpace(res.Text())
}
