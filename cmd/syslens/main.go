package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"time"
)

type OpenResult struct {
	Path    string        `json:"path"`
	Status  string        `json:"status"`
	Error   string        `json:"error,omitempty"`
	Elapsed time.Duration `json:"elapsed_ns"`
}

func main() {
	start := time.Now()

	asJSON := flag.Bool("json", false, "print JSON")
	flag.Parse()
	paths := flag.Args()
	pathsLen := len(paths)

	// Check for correct usage
	if pathsLen > 0 {

		count := 0
		// Go over all given paths
		for _, path := range paths[0:] {
			if handlePath(path, *asJSON) {
				count++
			}
		}
		if !*asJSON {
			fmt.Println("Opened:", count, "/", (pathsLen))
		}

		// Give Correct usage
	} else {
		fmt.Println("Usage: syslens <path> [path ...]")
	}
	elapsed := time.Since(start)
	if !*asJSON {
		fmt.Println("SysLens Finished in:", elapsed)
	}
}

/*
* This funcion handles a given path
* proccess it and prints the correspanding message
* Input: path string
* Output: Wheater opening the file was succsufull
 */
func handlePath(path string, asJSON bool) bool {
	start := time.Now()
	file, err := os.Open(path)
	elapsed := time.Since(start)

	// Check if we got an error
	if err != nil {

		// Check if error is cause of file not existing
		if errors.Is(err, os.ErrNotExist) {
			if asJSON {
				json.NewEncoder(os.Stdout).Encode(OpenResult{Path: path, Status: "not_found", Elapsed: elapsed})
			} else {
				fmt.Println("File not found at:", path, "after:", elapsed)
			}

			// Use the generic error message
		} else {
			if asJSON {
				json.NewEncoder(os.Stdout).Encode(OpenResult{Path: path, Status: "error", Error: err.Error(), Elapsed: elapsed})
			} else {
				fmt.Println("Error:", err, "after:", elapsed)
			}

		}

		// File opened normely
	} else {
		file.Close()
		if asJSON {
			json.NewEncoder(os.Stdout).Encode(OpenResult{Path: path, Status: "opened", Elapsed: elapsed})
		} else {
			fmt.Println("Opened:", path, "in:", elapsed)
		}
		return true
	}
	return false
}
