package main

import (
	"reflect"
	"testing"
)

func TestExtractPageData(t *testing.T) {
	inputURL := "https://blog.boot.dev"

	tests := []struct {
		name     string
		input    string
		expected PageData
	}{
		{
			name: "full data",
			input: `<html><body>
				<h1>Test Title</h1>
				<p>This is the first paragraph.</p>
				<a href="/link1">Link 1</a>
				<img src="/image1.jpg" alt="Image 1">
			</body></html>`,
			expected: PageData{
				URL:            "https://blog.boot.dev",
				H1:             "Test Title",
				FirstParagraph: "This is the first paragraph.",
				OutgoingLinks:  []string{"https://blog.boot.dev/link1"},
				ImageURLs:      []string{"https://blog.boot.dev/image1.jpg"},
			},
		},
		{
			name:  "empty body",
			input: `<html><body></body></html>`,
			expected: PageData{
				URL:            "https://blog.boot.dev",
				H1:             "",
				FirstParagraph: "",
				// Note: These might be nil or []string{} depending on your code
				OutgoingLinks: nil,
				ImageURLs:     nil,
			},
		},
		{
			name:  "paragraph priority in main",
			input: `<html><body><p>No</p><main><p>Yes</p></main></body></html>`,
			expected: PageData{
				URL:            "https://blog.boot.dev",
				H1:             "",
				FirstParagraph: "Yes",
				OutgoingLinks:  nil,
				ImageURLs:      nil,
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual := extractPageData(tc.input, inputURL)
			if !reflect.DeepEqual(actual, tc.expected) {
				t.Errorf("%s FAIL: \nExpected: %+v\nActual:   %+v", tc.name, tc.expected, actual)
			}
		})
	}
}
