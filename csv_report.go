package main

import (
	"encoding/csv"
	"fmt"
	"os"
	"strings"
)

func writeCSVReport(pages map[string]PageData, filename string) error {
	// Create the file
	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("could not create file: %v", err)
	}
	defer file.Close()

	// Initialize the CSV writer
	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Write the header row
	headers := []string{
		"page_url",
		"h1",
		"first_paragraph",
		"outgoing_link_urls",
		"image_urls",
	}
	if err := writer.Write(headers); err != nil {
		return fmt.Errorf("could not write headers: %v", err)
	}

	// Loop through the map and write each page as a row
	for _, data := range pages {
		// Join slices with semicolons
		links := strings.Join(data.OutgoingLinks, ";")
		images := strings.Join(data.ImageURLs, ";")

		row := []string{
			data.URL,
			data.H1,
			data.FirstParagraph,
			links,
			images,
		}

		if err := writer.Write(row); err != nil {
			return fmt.Errorf("could not write row for %s: %v", data.URL, err)
		}
	}

	return nil
}
