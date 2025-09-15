package main

import (
	"encoding/csv"
	"fmt"
	"os"
	"strings"
)

func writeCSVRport(pages map[string]PageData, filename string) error {
	fmt.Println("Creating CSV:")
	file, err := os.Create(filename)
	if err != nil {
		fmt.Printf("Error creating report file: %v", err)
		return err
	}
	defer file.Close()
	csv.NewWriter(file)

	writer := csv.NewWriter(file)
	defer writer.Flush()

	header := []string{"page_url", "h1", "first_paragraph", "outgoing_link_urls", "image_urls"}
	if err := writer.Write(header); err != nil {
		fmt.Println("Error writing header:", err)
		return err
	}

	for _, page := range pages {
		outgoingLinks := strings.Join(page.OutgoingLinks, "; ")
		imageURLs := strings.Join(page.ImageURLs, "; ")

		record := []string{
			page.URL,
			page.H1,
			page.FirstParagraph,
			outgoingLinks,
			imageURLs,
		}
		if err := writer.Write(record); err != nil {
			fmt.Println("Error writing record:", err)
			return err
		}
	}

	fmt.Println("CSV file successfully created.")
	return nil
}
