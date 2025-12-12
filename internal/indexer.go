package internal

import (
	"bytes"
	"context"
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"second/helpers"
	"second/models"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/elastic/go-elasticsearch/v8"
	"github.com/elastic/go-elasticsearch/v8/esapi"
)

func StartIndexing(es *elasticsearch.Client, dataDir string) {
	log.Println("--- Starting Offline Phase: Indexing ---")
	startTime := time.Now()

	files, err := os.ReadDir(dataDir)
	if err != nil {
		log.Fatalf("Error reading data directory: %s", err)
	}
	const IndexName = "html-indexer"
	for _, file := range files {
		if filepath.Ext(file.Name()) == ".html" {
			filePath := filepath.Join(dataDir, file.Name())
			doc, err := parseHTML(filePath)
			if err != nil {
				log.Printf("Error parsing %s: %s", file.Name(), err)
				continue
			}

			// Index the document
			data, _ := json.Marshal(doc)
			req := esapi.IndexRequest{
				Index:      IndexName,
				DocumentID: "", // Let ES generate ID
				Body:       bytes.NewReader(data),
				Refresh:    "true",
			}
			res, err := req.Do(context.Background(), es)
			if err != nil {
				log.Printf("Error indexing %s: %s", file.Name(), err)
			}
			res.Body.Close()
		}
	}

	log.Printf("Indexing completed in %s", time.Since(startTime))
}

func parseHTML(filePath string) (models.Document, error) {
	// Open file
	f, err := os.Open(filePath)
	if err != nil {
		return models.Document{}, err
	}
	defer f.Close()

	// Parse with GoQuery
	doc, err := goquery.NewDocumentFromReader(f)
	if err != nil {
		return models.Document{}, err
	}

	// Helper to extract and join text from multiple tags of same type
	extract := func(selector string) string {
		var texts []string
		doc.Find(selector).Each(func(i int, s *goquery.Selection) {
			texts = append(texts, strings.TrimSpace(s.Text()))
		})
		return helpers.NormalizePersian(strings.Join(texts, " "))
	}

	url := filepath.Base(filePath)

	return models.Document{
		URL:   url,
		Title: extract("title"),
		Body:  extract("body"),
		H1:    extract("h1"),
		H2:    extract("h2"),
		H3:    extract("h3"),
		H4:    extract("h4"),
		H5:    extract("h5"),
		H6:    extract("h6"),
	}, nil
}
