package main

import (
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// merge script so that it outputs clean Markdown with proper line breaks and separators for each Sarga
func main() {
	inputFolder := "output" // <- change to your folder containing all text files
	outputFile := "ramayana_full_1.md"

	files, err := ioutil.ReadDir(inputFolder)
	if err != nil {
		log.Fatalf("Error reading folder: %v", err)
	}

	// Collect filenames
	var filenames []string
	for _, f := range files {
		if !f.IsDir() && strings.HasSuffix(f.Name(), ".txt") {
			filenames = append(filenames, f.Name())
		}
	}

	// Sort filenames (assuming naming like 1_1.txt, 1_2.txt etc.)
	sort.Strings(filenames)

	out, err := os.Create(outputFile)
	if err != nil {
		log.Fatalf("Error creating output file: %v", err)
	}
	defer out.Close()

	for _, fname := range filenames {
		data, err := ioutil.ReadFile(filepath.Join(inputFolder, fname))
		if err != nil {
			log.Printf("Error reading file %s: %v", fname, err)
			continue
		}

		// Write content with line breaks
		content := string(data)
		out.WriteString(content + "\n\n") // double newline for Markdown paragraph
	}

	fmt.Printf("Markdown file created: %s\n", outputFile)
	fmt.Println("Now convert it to PDF using Pandoc:")
	fmt.Println("pandoc ramayana_full.md -o ramayana_full.pdf --metadata title='Valmiki Ramayana' --metadata author='Valmiki' -V geometry:margin=1in -V fontsize=12pt")
}
