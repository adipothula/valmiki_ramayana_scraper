package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// Define Kandas and number of Sargas in each
var kandas = map[int]string{
	// 1: "BALAKANDA",
	// 2: "AYODHYAKANDA",
	// 3: "ARANYAKANDA",
	// 4: "KISHKINDAKANDA",
	// 5: "SUNDARAKANDA",
	6: "YUDDHAKANDA",
}

var sargasPerKanda = map[int]int{
	// 1: 77,
	// 2: 119,
	// 3: 75,
	// 4: 67,
	// 5: 68,
	6: 131,
}

func main() {
	baseURL := "https://www.valmiki.iitk.ac.in/sloka?field_kanda_tid=%d&language=dv&field_sarga_value=%d"

	for kandaID, kandaName := range kandas {
		fmt.Printf("Processing %s...\n", kandaName)
		fileName := fmt.Sprintf("%s.txt", kandaName)
		file, err := os.Create(fileName)
		if err != nil {
			log.Fatal(err)
		}
		defer file.Close()

		for sarga := 1; sarga <= sargasPerKanda[kandaID]; sarga++ {
			url := fmt.Sprintf(baseURL, kandaID, sarga)
			fmt.Printf("Fetching %s - Sarga %d\n", kandaName, sarga)

			res, err := http.Get(url)
			if err != nil {
				log.Printf("Failed to fetch Sarga %d: %v\n", sarga, err)
				continue
			}
			if res.StatusCode != 200 {
				log.Printf("Non-200 status code for Sarga %d: %d\n", sarga, res.StatusCode)
				res.Body.Close()
				continue
			}

			doc, err := goquery.NewDocumentFromReader(res.Body)
			res.Body.Close()
			if err != nil {
				log.Printf("Failed to parse HTML for Sarga %d: %v\n", sarga, err)
				continue
			}

			// Loop over each sloka (views-row)
			doc.Find(".views-row").Each(func(i int, s *goquery.Selection) {
				sanskrit := s.Find(".views-field-body .field-content").Text()
				translation := s.Find(".views-field-field-htetrans .field-content").Text()
				explanation := s.Find(".views-field-field-explanation .field-content").Text()

				// Clean text
				sanskrit = strings.TrimSpace(sanskrit)
				translation = strings.TrimSpace(translation)
				explanation = strings.TrimSpace(explanation)

				if sanskrit != "" {
					file.WriteString(sanskrit + "\n")
				}
				if translation != "" {
					file.WriteString(translation + "\n")
				}
				if explanation != "" {
					file.WriteString(explanation + "\n")
				}
				file.WriteString(strings.Repeat("-", 40) + "\n")
			})
		}
		fmt.Printf("%s saved successfully!\n", fileName)
	}

	fmt.Println("All Kandas and Sargas processed.")
}
