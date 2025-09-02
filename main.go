package main

import (
	"encoding/csv"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/gocolly/colly"
	"github.com/gocolly/colly/debug"
)

type Stock struct {
	company, price, change string
}

func main() {
	ticker := []string{
		"MSFT",
		"IBM",
		"GE",
		"UNP",
		"COST",
		"MCD",
		"V",
		"WMT",
		"DIS",
		"MMM",
		"INTC",
		"AXP",
		"AAPL",
		"BA",
		"CSCO",
		"GS",
		"JPM",
		"CRM",
		// Removed "V2" as it's not a valid ticker
	}

	stocks := []Stock{}

	// Create collector with debugging
	c := colly.NewCollector(
		colly.Debugger(&debug.LogDebugger{}),
	)

	// Set realistic headers to avoid blocking
	c.UserAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"

	c.OnRequest(func(r *colly.Request) {
		r.Headers.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/webp,*/*;q=0.8")
		r.Headers.Set("Accept-Language", "en-US,en;q=0.5")
		r.Headers.Set("Accept-Encoding", "gzip, deflate")
		r.Headers.Set("Connection", "keep-alive")
		r.Headers.Set("Upgrade-Insecure-Requests", "1")
		fmt.Println("Visiting:", r.URL)
	})

	c.OnError(func(r *colly.Response, err error) {
		log.Printf("Error visiting %s: %v", r.Request.URL, err)
	})

	c.OnResponse(func(r *colly.Response) {
		fmt.Printf("Response received from %s, status: %d, size: %d bytes\n",
			r.Request.URL, r.StatusCode, len(r.Body))
	})

	// Debug: Print all HTML content to see what we're getting
	c.OnHTML("html", func(e *colly.HTMLElement) {
		fmt.Printf("Page title: %s\n", e.ChildText("title"))

		// Check if page contains the expected elements
		if strings.Contains(e.Text, "quote") || strings.Contains(e.Text, "price") {
			fmt.Println("✓ Page seems to contain stock data")
		} else {
			fmt.Println("✗ Page might not contain expected stock data")
		}
	})

	// Try multiple selectors for different Yahoo Finance layouts
	c.OnHTML("body", func(e *colly.HTMLElement) {
		stock := Stock{}
		ticker := ""

		// Extract ticker from URL
		url := e.Request.URL.String()
		parts := strings.Split(url, "/quote/")
		if len(parts) > 1 {
			ticker = strings.TrimSuffix(strings.Split(parts[1], "/")[0], "/")
		}

		// Try different selectors for company name
		stock.company = e.ChildText("h1[data-reactid]")
		if stock.company == "" {
			stock.company = e.ChildText("h1")
		}
		if stock.company == "" {
			stock.company = ticker // Use ticker as fallback
		}

		// Try different selectors for price
		stock.price = e.ChildText("fin-streamer[data-field='regularMarketPrice']")
		if stock.price == "" {
			stock.price = e.ChildText("span[data-reactid] fin-streamer")
		}
		if stock.price == "" {
			stock.price = e.ChildText("div[data-field='regularMarketPrice']")
		}

		// Try different selectors for change
		stock.change = e.ChildText("fin-streamer[data-field='regularMarketChangePercent']")
		if stock.change == "" {
			stock.change = e.ChildText("span[data-field='regularMarketChangePercent']")
		}

		fmt.Printf("Extracted - Company: '%s', Price: '%s', Change: '%s'\n",
			stock.company, stock.price, stock.change)

		// Only add if we got at least company name or price
		if stock.company != "" || stock.price != "" {
			stocks = append(stocks, stock)
		}
	})

	// Visit URLs with proper error handling and delays
	for i, t := range ticker {
		url := fmt.Sprintf("https://finance.yahoo.com/quote/%s/", t)

		fmt.Printf("\n--- Processing %s (%d/%d) ---\n", t, i+1, len(ticker))

		err := c.Visit(url)
		if err != nil {
			log.Printf("Error visiting %s: %v", url, err)
		}

		// Add delay between requests
		if i < len(ticker)-1 { // Don't wait after the last request
			fmt.Println("Waiting 2 seconds before next request...")
			time.Sleep(2 * time.Second)
		}
	}

	// Wait for all requests to complete
	c.Wait()

	fmt.Printf("\n=== RESULTS ===\n")
	fmt.Printf("Collected %d stock entries\n", len(stocks))

	for i, stock := range stocks {
		fmt.Printf("%d. Company: %s, Price: %s, Change: %s\n",
			i+1, stock.company, stock.price, stock.change)
	}

	// Create CSV file
	file, err := os.Create("stocks.csv")
	if err != nil {
		log.Fatalf("Failed to create output csv file: %v", err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Write headers
	headers := []string{"company", "price", "change"}
	if err := writer.Write(headers); err != nil {
		log.Fatalf("Failed to write headers: %v", err)
	}

	// Write stock data
	for _, stock := range stocks {
		record := []string{stock.company, stock.price, stock.change}
		if err := writer.Write(record); err != nil {
			log.Printf("Failed to write record: %v", err)
		}
	}

	fmt.Printf("Data written to stocks.csv\n")
}

// package main

// import (
// 	"encoding/csv"
// 	"fmt"
// 	"log"
// 	"os"

// 	"github.com/gocolly/colly"
// )

// type Stock struct {
// 	company, price, change string
// }

// // these below are the company
// func main() {
// 	ticker := []string{
// 		"MSFT",
// 		"IBM",
// 		"GE",
// 		"UNP",
// 		"COST",
// 		"MCD",
// 		"V",
// 		"WMT",
// 		"DIS",
// 		"MMM",
// 		"INTC",
// 		"AXP",
// 		"AAPL",
// 		"BA",
// 		"CSCO",
// 		"GS",
// 		"JPM",
// 		"CRM",
// 		"V2",
// 	}

// 	stocks := []Stock{}

// 	c := colly.NewCollector()

// 	// This line is the request from the websites that i trying to get information
// 	c.OnRequest(func(r *colly.Request) {
// 		fmt.Println("visiting:", r.URL)
// 	})

// 	c.OnError(func(_ *colly.Response, err error) {
// 		log.Println("Something went wrong: ", err)
// 	})

// 	c.OnHTML("div#quote-header-info", func(e *colly.HTMLElement) {
// 		stock := Stock{}

// 		stock.company = e.ChildText("h1")
// 		fmt.Println("Company:", stock.company)
// 		stock.price = e.ChildText("fin-streamer[data-field='regularMarketPrice']")
// 		fmt.Println("Price:", stock.price)
// 		stock.change = e.ChildText("fin-streamer[data-field='regularMarketChangePercent']")
// 		fmt.Println("Change:", stock.change)

// 		stocks = append(stocks, stock)
// 	})
// 	c.Wait()
// 	for _, t := range ticker {
// 		c.Visit("https://finance.yahoo.com/quote/" + t + "/")
// 	}

// 	fmt.Println(stocks)

// 	file, err := os.Create("stocks.csv")
// 	if err != nil {
// 		log.Fatalln("failed to create ouput csv file", err)

// 	}
// 	defer file.Close()

// 	writer := csv.NewWriter(file)
// 	headers := []string{
// 		"company",
// 		"price",
// 		"change",
// 	}
// 	writer.Write(headers)

// 	for _, stock := range stocks {
// 		record := []string{
// 			stock.company,
// 			stock.price,
// 			stock.change,
// 		}
// 		writer.Write(record)
// 	}
// 	defer writer.Flush()
// }
