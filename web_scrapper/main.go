package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/gocolly/colly/v2"
)

type Quote struct {
	Text   string `json:"quote"`
	Author string `json:"author"`
}

func main() {
	var quoteList []Quote

	c := colly.NewCollector(
		colly.AllowedDomains("quotes.toscrape.com"),
	)

	//Looks for .quote in the htmls elements
	c.OnHTML(".quote", func(e *colly.HTMLElement) {
		quoteText := e.ChildText(".text")
		author := e.ChildText(".author")
		quoteList = append(quoteList, Quote{quoteText, author})
		// fmt.Printf("Quote: %s\nAuthor: %s\n---\n", quoteText, author)
	})

	// 3. Set up an OnRequest callback for logging
	c.OnRequest(func(r *colly.Request) {
		fmt.Println("Visiting:", r.URL.String())
	})

	c.OnError(func(_ *colly.Response, err error) {
		log.Println("Something went wrong:", err)
	})

	// 5. Start scraping
	err := c.Visit("https://quotes.toscrape.com/")
	if err != nil {
		log.Fatal(err)
	}

	if len(quoteList) > 0 {
		// MarshalIndent makes the JSON pretty and readable
		jsonData, err := json.MarshalIndent(quoteList, "", "  ")
		if err != nil {
			log.Fatalf("Error formatting JSON: %v", err)
		}

		// Write the formatted JSON to the file
		err = os.WriteFile("quotes.json", jsonData, 0644)
		if err != nil {
			log.Fatalf("Error writing file: %v", err)
		}

		fmt.Println("Successfully saved", len(quoteList), "quotes to quotes.json")
	} else {
		fmt.Println("No quotes were scraped.")
	}

}
