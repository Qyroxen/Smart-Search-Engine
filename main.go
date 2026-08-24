package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Println("Usage: smart-search <query> <directory>")
		return
	}
	query := strings.ToLower(os.Args[1])
	dir := os.Args[2]
	fmt.Printf("Searching for '%s' in %s\n\n", query, dir)
	results := 0
	var files []string
	f, err := os.Open(dir)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	ln := 0
	for scanner.Scan() {
		ln++
		line := scanner.Text()
		if strings.Contains(strings.ToLower(line), query) {
			results++
			files = append(files, fmt.Sprintf("  Line %d: %s", ln, strings.TrimSpace(line)))
		}
	}
	fmt.Printf("Found %d matches in %d lines\n\n", results, ln)
	for _, r := range files {
		fmt.Println(r)
	}
}