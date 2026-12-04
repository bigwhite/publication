package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"example.com/go-knowledge-engine/internal/fulltext"
)

func main() {
	root := flag.String("root", "./knowledge", "knowledge directory")
	dbPath := flag.String("db", "", "SQLite index path")
	query := flag.String("q", "", "search query")
	scope := flag.String("scope", "all", "search scope: all, title, tags")
	phrase := flag.Bool("phrase", false, "search as an exact phrase")
	rebuild := flag.Bool("rebuild", false, "rebuild full-text index")
	limit := flag.Int("limit", 10, "maximum result count")
	flag.Parse()

	if *dbPath == "" {
		*dbPath = filepath.Join(*root, ".index", "fulltext.db")
	}

	idx, err := fulltext.Open(*dbPath)
	if err != nil {
		log.Fatal(err)
	}
	defer idx.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	if *rebuild {
		if err := idx.Rebuild(ctx, *root); err != nil {
			log.Fatal(err)
		}
		fmt.Println("full-text index rebuilt")
	}

	if *query == "" {
		if !*rebuild {
			flag.Usage()
			os.Exit(2)
		}
		return
	}

	results, err := idx.Search(ctx, fulltext.Options{
		Query:  *query,
		Scope:  *scope,
		Phrase: *phrase,
		Limit:  *limit,
	})
	if err != nil {
		log.Fatal(err)
	}

	if len(results) == 0 {
		fmt.Println("no results")
		return
	}

	for i, result := range results {
		fmt.Printf("%d. %s\n", i+1, result.Title)
		fmt.Printf("   path:  %s\n", result.Path)
		fmt.Printf("   score: %.6f\n", result.Score)
		fmt.Printf("   %s\n\n", result.Snippet)
	}
}
