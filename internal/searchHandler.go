package internal

import (
	"bytes"
	"context"
	"encoding/json"
	"github.com/elastic/go-elasticsearch/v8"
	"net/http"
	"second/helpers"
	"time"
)

func SearchHandler(es *elasticsearch.Client, w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	if query == "" {
		http.Error(w, "Query parameter 'q' is missing", http.StatusBadRequest)
		return
	}

	start := time.Now()
	query = helpers.NormalizePersian(query)

	var buf bytes.Buffer

	// --- THIS IS WHERE YOU TUNE THE RANKING WEIGHTS (BOOSTS) ---
	// Ensure Title^12 > H1^10 > H2^9 > ... > Body^1
	queryMap := map[string]interface{}{
		"query": map[string]interface{}{
			"multi_match": map[string]interface{}{
				"query": query,
				"fields": []string{
					"title^12", // HIGHEST BOOST: Title
					"h1^10",    // 2nd Highest
					"h2^9",
					"h3^8",
					"h4^7",
					"h5^6",
					"h6^5",
					"body^1", // Lowest Boost: General Body Text
				},
				"fuzziness": "2",   // PDF Req: Handle up to 2 errors
				"operator":  "and", // PDF Req: Default AND
				"type":      "best_fields",
			},
		},
		"highlight": map[string]interface{}{
			"fields": map[string]interface{}{
				"body": map[string]interface{}{},
			},
		},
	}
	// -------------------------------------------------------------

	if err := json.NewEncoder(&buf).Encode(queryMap); err != nil {
		http.Error(w, "Error encoding query", http.StatusInternalServerError)
		return
	}

	const IndexName = "html-indexer"
	// Perform Search (rest of the logic is unchanged)
	res, err := es.Search(
		es.Search.WithContext(context.Background()),
		es.Search.WithIndex(IndexName),
		es.Search.WithBody(&buf),
		es.Search.WithTrackTotalHits(true),
	)
	if err != nil {
		http.Error(w, "Search failed", http.StatusInternalServerError)
		return
	}
	defer res.Body.Close()

	var result map[string]interface{}
	json.NewDecoder(res.Body).Decode(&result)

	response := map[string]interface{}{
		"time_taken": time.Since(start).String(),
		"results":    result["hits"],
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
