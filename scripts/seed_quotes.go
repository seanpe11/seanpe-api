// Script to seed the database with quotes from data/quotes.json
// Run with: go run scripts/seed_quotes.go
package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/lib/pq"
	_ "github.com/lib/pq"
)

type Quote struct {
	Quote    string   `json:"quote"`
	Author   string   `json:"author"`
	Source   string   `json:"source"`
	Category string   `json:"category"`
	Tags     []string `json:"tags"`
}

func main() {
	// Load .env
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not found, using environment variables")
	}

	// Connect to database
	db, err := sql.Open("postgres", os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatal("Failed to ping database:", err)
	}
	fmt.Println("Connected to database!")

	// Read quotes JSON
	data, err := os.ReadFile("data/quotes.json")
	if err != nil {
		log.Fatal("Failed to read quotes.json:", err)
	}

	var quotes []Quote
	if err := json.Unmarshal(data, &quotes); err != nil {
		log.Fatal("Failed to parse quotes.json:", err)
	}

	fmt.Printf("Found %d quotes to seed\n", len(quotes))
	fmt.Printf("Seeding quotes...\n")

	// Insert each quote
	inserted := 0
	skipped := 0

	for _, q := range quotes {
		// Check if quote already exists (by matching quote text)
		var exists bool
		err := db.QueryRow("SELECT EXISTS(SELECT 1 FROM spa_pkms_quotes WHERE quote = $1)", q.Quote).Scan(&exists)
		if err != nil {
			log.Printf("Error checking quote existence: %v", err)
			continue
		}

		if exists {
			fmt.Printf("Skipping quote %s (already exists)\n", q.Quote[:10]+"...")
			skipped++
			continue
		}

		// Insert the quote
		_, err = db.Exec(`
			INSERT INTO spa_pkms_quotes (quote, author, source, category, tags)
			VALUES ($1, $2, $3, $4, $5)
		`, q.Quote, q.Author, q.Source, q.Category, pq.Array(q.Tags))

		if err != nil {
			log.Printf("Error inserting quote by %s: %v", q.Author, err)
			continue
		}

		fmt.Printf("Inserted quote %s", q.Quote[:10]+"...")
		inserted++
	}

	fmt.Printf("\nSeeding complete!\n")
	fmt.Printf("  Inserted: %d\n", inserted)
	fmt.Printf("  Skipped (already exists): %d\n", skipped)
}
