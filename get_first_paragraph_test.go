package main

import "testing"

func TestGetH1FromHTML(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "basic h1",
			input:    "<html><body><h1>Test Title</h1></body></html>",
			expected: "Test Title",
		},
		{
			name:     "missing h1",
			input:    "<html><body><p>No title here</p></body></html>",
			expected: "",
		},
		{
			name:     "h1 with extra whitespace",
			input:    "<html><body><h1>  Title with spaces  </h1></body></html>",
			expected: "Title with spaces",
		},
		{
			name:     "multiple h1s - picks the first",
			input:    "<html><body><h1>First</h1><h1>Second</h1></body></html>",
			expected: "First",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual := getH1FromHTML(tc.input)
			if actual != tc.expected {
				t.Errorf("Test '%s' FAIL: expected %q, got %q", tc.name, tc.expected, actual)
			}
		})
	}
}

func TestGetFirstParagraphFromHTML(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "basic paragraph",
			input:    "<html><body><p>Hello World</p></body></html>",
			expected: "Hello World",
		},
		{
			name: "main priority",
			input: `<html><body>
						<p>Should be ignored</p>
						<main><p>The important stuff</p></main>
					</body></html>`,
			expected: "The important stuff",
		},
		{
			name:     "no paragraphs",
			input:    "<html><body><div>Empty</div></body></html>",
			expected: "",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual := getFirstParagraphFromHTML(tc.input)
			if actual != tc.expected {
				t.Errorf("FAIL: %s | expected: %q, actual: %q", tc.name, tc.expected, actual)
			}
		})
	}
}
