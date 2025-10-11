package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/sancg/godoc-gen/internal/cleaner"
	"github.com/sancg/godoc-gen/internal/converter"
	"github.com/sancg/godoc-gen/internal/fetcher"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatalf("Usage: godoc_gen <URL>")
	}

	url := os.Args[1]
	ctx := context.Background()

	fmt.Println("📥 Fetching page:", url)
	html, err := fetcher.Fetch(ctx, url)

	if err != nil {
		log.Fatalf("Failed to fetch page: %v", err)
	}

	fmt.Println("🧹 Cleaning HTML...")
	cleaned, title := cleaner.ExtractMainContent(html)

	fmt.Println("📚 Converting to EPUB...")
	filename := converter.ToEPUB(cleaned, title)
	fmt.Println("✅ EPUB saved as:", filename)
}
