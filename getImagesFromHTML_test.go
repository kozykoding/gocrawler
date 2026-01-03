package main

import (
	"net/url"
	"reflect"
	"testing"
)

func TestGetImagesFromHTML(t *testing.T) {
	baseURL, _ := url.Parse("https://blog.boot.dev")

	tests := []struct {
		name     string
		input    string
		expected []string
	}{
		{
			name:     "relative image",
			input:    `<img src="/logo.png">`,
			expected: []string{"https://blog.boot.dev/logo.png"},
		},
		{
			name:     "2nd test image",
			input:    `<img src="/2ndlogo.png">`,
			expected: []string{"https://blog.boot.dev/2ndlogo.png"},
		},
		{
			name:     "3rd testing image",
			input:    `<img src="/3rdlogo.png">`,
			expected: []string{"https://blog.boot.dev/3rdlogo.png"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual, err := getImagesFromHTML(tc.input, baseURL)
			if err != nil {
				t.Errorf("unexpected error: %v", err)
			}
			// Use reflect.DeepEqual to compare slices
			if !reflect.DeepEqual(actual, tc.expected) {
				t.Errorf("FAIL: %s | expected %v, got %v", tc.name, tc.expected, actual)
			}
		})
	}
}
