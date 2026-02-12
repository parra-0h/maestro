package main

import (
	"encoding/json"
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("/v1/completions", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Prompt string `json:"prompt"`
		}
		json.NewDecoder(r.Body).Decode(&req)

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"response": "Procesado: " + req.Prompt,
		})
	})

	log.Println("🎼 Maestro sirviendo en http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
