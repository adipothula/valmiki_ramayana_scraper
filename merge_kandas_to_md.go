package main

import (
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
)

func main() {
	kandas := []string{
		"BALAKANDA.txt",
		"AYODHYAKANDA.txt",
		"ARANYAKANDA.txt",
		"KISHKINDAKANDA.txt",
		"SUNDARAKANDA.txt",
		"YUDDHAKANDA.txt",
	}

	inputFolder := "output" // folder containing your six files
	outputFile := "ramayana_full.md"

	out, err := os.Create(outputFile)
	if err != nil {
		fmt.Println("Error creating markdown file:", err)
		return
	}
	defer out.Close()

	for _, kanda := range kandas {
		path := filepath.Join(inputFolder, kanda)
		data, err := ioutil.ReadFile(path)
		if err != nil {
			fmt.Println("Error reading file:", kanda, err)
			continue
		}
		// Add a header for each Kanda
		out.WriteString(fmt.Sprintf("# %s\n\n", kanda[:len(kanda)-4])) // remove .txt
		out.Write(data)
		out.WriteString("\n\n")
	}

	fmt.Println("Markdown file created:", outputFile)
	fmt.Println("Now convert it to EPUB using pandoc:")
	fmt.Println("pandoc ramayana_full.md -o ramayana.epub --metadata title='Valmiki Ramayana' --metadata author='Valmiki'")
}
