package main

import (
	"net/url"
	"reflect"
	"testing"
)

func TestGetURLsFromHTML(t *testing.T) {
	baseURL, _ := url.Parse("https://blog.boot.dev")

	tests := []struct {
		name     string
		input    string
		expected []string
	}{
		{
			name:     "first link",
			input:    `<a href="https://blog.boot.dev">`,
			expected: []string{"https://blog.boot.dev"},
		},
		{
			name:     "2nd link",
			input:    `<a href="https://kozykoding.com">`,
			expected: []string{"https://kozykoding.com"},
		},
		{
			name:     "3rd link",
			input:    `<a href="https://kozyy.app">`,
			expected: []string{"https://kozyy.app"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual, err := getURLsFromHTML(tc.input, baseURL)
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
