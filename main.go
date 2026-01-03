package main

import (
	"fmt"
	"os"
)

func main() {
	// Check if the number of arguments is less than 2
	if len(os.Args) < 2 {
		fmt.Println("no website provided")
		os.Exit(1)
	}

	// Check if the number of arguments is more than 2
	if len(os.Args) > 2 {
		fmt.Println("too many arguments provided")
		os.Exit(1)
	}

	// We have exactly one argument
	baseURL := os.Args[1]

	fmt.Printf("starting crawl of: %s\n", baseURL)
}
