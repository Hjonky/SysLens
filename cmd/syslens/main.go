package main

import (
	"fmt"
	"os"
	"time"
)

func main() {
	// Check for correct usage~
	if len(os.Args) > 1 {
		start := time.Now()
		file, err := os.Open(os.Args[1])
		elapsed := time.Since(start)

		// Check if we got an error
		if err != nil {
			fmt.Println("Error:", err, "after:", elapsed)

			// File opened normely
		} else {
			file.Close()
			fmt.Println("Opened:", os.Args[1], "in:", elapsed)
			return
		}
		// Give Correct usage
	} else {
		fmt.Println("Usage: syslens <path>")
	}
}
