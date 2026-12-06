package main

import (
	"errors"
	"fmt"
	"os"
	"time"
)

func main() {
	start := time.Now()
	argsLen := len(os.Args)

	// Check for correct usage
	if argsLen > 1 {

		count := 0
		// Go over all given paths
		for _, path := range os.Args[1:] {
			if handlePath(path) {
				count++
			}
		}
		fmt.Println("Opened:", count, "/", (argsLen - 1))

		// Give Correct usage
	} else {
		fmt.Println("Usage: syslens <path> [path ...]")
	}
	elapsed := time.Since(start)
	fmt.Println("SysLens Finished in:", elapsed)
}

/*
* This funcion handles a given path
* proccess it and prints the correspanding message
* Input: path string
* Output: Wheater opening the file was succsufull
 */
func handlePath(path string) bool {
	start := time.Now()
	file, err := os.Open(path)
	elapsed := time.Since(start)

	// Check if we got an error
	if err != nil {

		// Check if error is cause of file not existing
		if errors.Is(err, os.ErrNotExist) {
			fmt.Println("File not found at:", path, "after:", elapsed)

			// Use the generic error message
		} else {
			fmt.Println("Error:", err, "after:", elapsed)
		}

		// File opened normely
	} else {
		file.Close()
		fmt.Println("Opened:", path, "in:", elapsed)
		return true
	}
	return false
}
