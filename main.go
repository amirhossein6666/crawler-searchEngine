package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"second/internal"

	//"net/http"
	"github.com/elastic/go-elasticsearch/v8"
)

//TIP <p>To run your code, right-click the code and select <b>Run</b>.</p> <p>Alternatively, click
// the <icon src="AllIcons.Actions.Execute"/> icon in the gutter and select the <b>Run</b> menu item from here.</p>

func main() {
	// 1. Initialize ES Client with Configuration (The configured part)
	// You can change "http://localhost:9200" to your custom address/port here.
	cfg := elasticsearch.Config{
		Addresses: []string{"http://localhost:9200"},
	}
	es, err := elasticsearch.NewClient(cfg)
	if err != nil {
		log.Fatalf("Error creating the Elasticsearch client: %s", err)
	}

	// Test the connection to Elasticsearch
	res, err := es.Info()
	if err != nil {
		log.Fatalf("Error getting response from Elasticsearch: %s", err)
	}
	defer res.Body.Close()
	if res.IsError() {
		log.Fatalf("Elasticsearch client connection failed: %s", res.String())
	} else {
		log.Println("Successfully connected to Elasticsearch.")
	}

	// 2. Handle Command Line Arguments for Indexing or Server mode
	// Usage:
	//   ./search_engine index <html_dir> <map_file>
	//   ./search_engine server
	//if len(os.Args) < 2 {
	//	fmt.Println("Usage: ./engine [index <html_dir> <map_file> | server]")
	//	return
	//}

	mode := os.Args[1]

	if mode == "index" {
		//if len(os.Args) < 4 {
		//	log.Fatal("Usage: ./engine index <html_dir> <map_file>")
		//}

		internal.StartIndexing(es, "./htmls")
	} else if mode == "server" {
		// 3. Setup HTTP Handlers for the Online Phase
		http.HandleFunc("/search", func(w http.ResponseWriter, r *http.Request) {
			internal.SearchHandler(es, w, r)
		})

		// Serve static HTML for the UI (The Web Interface requirement)
		http.Handle("/", http.FileServer(http.Dir("./htmls")))

		fmt.Println("Server running on http://localhost:8080. Query example: /search?q=Yazd+uni")
		log.Fatal(http.ListenAndServe(":8080", nil))
	} else {
		fmt.Println("Invalid mode. Use 'index' or 'server'.")
	}
}
