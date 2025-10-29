package main

import (
	"bufio"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	// Folder where your scraped text files are
	inputFolder := "./output" // change if needed
	outputFile := "ramayana_full.md"

	// Open output markdown file
	out, err := os.Create(outputFile)
	if err != nil {
		panic(err)
	}
	defer out.Close()

	// List of Kandas in order
	kandas := []string{
		"BALAKANDA", "AYODHYAKANDA", "ARANYAKANDA",
		"KISHKINDAKANDA", "SUNDARAKANDA", "YUDDHAKANDA",
	}

	for _, k := range kandas {
		// Write Kanda header
		out.WriteString(fmt.Sprintf("# %s\n\n", k))

		// Read all sarga files in this Kanda folder (assuming files named like "BALAKANDA_1.txt")
		kandaPath := filepath.Join(inputFolder, k)
		err := filepath.WalkDir(kandaPath, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() || !strings.HasSuffix(d.Name(), ".txt") {
				return nil
			}

			// Extract sarga number from file name
			nameParts := strings.Split(d.Name(), "_")
			sargaName := strings.TrimSuffix(d.Name(), ".txt")
			if len(nameParts) > 1 {
				sargaName = strings.ReplaceAll(nameParts[1], ".txt", "")
			}

			// Write Sarga header
			out.WriteString(fmt.Sprintf("## Sarga %s\n\n", sargaName))

			// Read content
			file, err := os.Open(path)
			if err != nil {
				return err
			}
			defer file.Close()

			scanner := bufio.NewScanner(file)
			for scanner.Scan() {
				line := scanner.Text()
				out.WriteString(line + "\n")
			}
			out.WriteString("\n") // extra spacing after each sarga
			return nil
		})
		if err != nil {
			fmt.Println("Error reading folder:", err)
		}
	}

	fmt.Println("Markdown file created:", outputFile)
	fmt.Println("Now you can convert it to EPUB using pandoc:")
	fmt.Println("pandoc ramayana_full.md -o ramayana.epub --metadata title='Valmiki Ramayana' --metadata author='Valmiki'")
}
