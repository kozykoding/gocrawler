package main

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
)

func getFirstParagraphFromHTML(html string) string {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return ""
	}

	// 1. Try to find p inside main
	res := doc.Find("main p").First()

	// 2. If res is empty, try to find any p
	if res.Length() == 0 {
		res = doc.Find("p").First()
	}

	return strings.TrimSpace(res.Text())
}
