package utils

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
)

func GetRealSpotPrice() float64 {
	// Path to the Python scraper
	scriptPath := "./scripts/scrape_es_price.py"

	// Execute the Python script using the project's venv
	pythonPath := "./venv/bin/python"
	if _, err := os.Stat(pythonPath); os.IsNotExist(err) {
		pythonPath = "python3" // fallback to system python
	}

	cmd := exec.Command(pythonPath, scriptPath)

	output, err := cmd.Output()
	if err != nil {
		log.Fatalf("Failed to get real spot price: %v\nOutput: %s", err, output)
	}

	// Parse JSON response
	var result struct {
		Price float64 `json:"price"`
		Error string  `json:"error"`
	}
	if err := json.Unmarshal(output, &result); err != nil {
		log.Fatalf("Failed to parse spot price JSON: %v\nRaw output: %s", err, string(output))
	}

	if result.Error != "" {
		log.Fatalf("Scraper error: %s", result.Error)
	}

	if result.Price == 0 {
		log.Fatal("Scraper returned price=0, which is invalid")
	}

	fmt.Printf("✅ Real spot price from Barchart: %.2f\n", result.Price)
	return result.Price
}
