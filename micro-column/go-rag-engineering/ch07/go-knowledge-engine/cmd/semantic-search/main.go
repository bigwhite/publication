package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"example.com/go-knowledge-engine/internal/semantic"
)

func main() {
	var (
		action     = flag.String("action", "search", "rebuild or search")
		root       = flag.String("root", "./knowledge", "knowledge directory")
		query      = flag.String("query", "", "search query")
		collection = flag.String("collection", "knowledge", "Qdrant collection")
		qdrantURL  = flag.String("qdrant", "http://localhost:6333", "Qdrant URL")
		embedURL   = flag.String("embedding-url", "https://api.openai.com/v1", "embedding API base URL")
		model      = flag.String("model", "text-embedding-3-small", "embedding model")
		dimension  = flag.Int("dimension", 1536, "embedding vector dimension")
		chunkSize  = flag.Int("chunk-size", 800, "maximum chunk size in runes")
		overlap    = flag.Int("overlap", 100, "chunk overlap in runes")
		batchSize  = flag.Int("batch-size", 32, "embedding batch size")
		topK       = flag.Int("top-k", 5, "number of search results")
	)
	flag.Parse()

	apiKey := os.Getenv("OPENAI_API_KEY")
	qdrantKey := os.Getenv("QDRANT_API_KEY")

	embedder := semantic.NewOpenAIEmbedder(
		*embedURL,
		apiKey,
		*model,
	)
	embedder.Dimensions = *dimension

	store := semantic.NewQdrantClient(
		*qdrantURL,
		qdrantKey,
	)

	config := semantic.Config{
		Root:           *root,
		Collection:     *collection,
		EmbeddingModel: *model,
		Dimension:      *dimension,
		BatchSize:      *batchSize,
		ChunkSize:      *chunkSize,
		ChunkOverlap:   *overlap,
	}

	engine := semantic.NewEngine(
		config,
		embedder,
		store,
	)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		30*time.Minute,
	)
	defer cancel()

	switch *action {
	case "rebuild":
		if err := engine.Build(ctx); err != nil {
			log.Fatalf("rebuild semantic index: %v", err)
		}
		fmt.Println("semantic index rebuilt successfully")

	case "search":
		if *query == "" {
			log.Fatal("search requires -query")
		}

		results, err := engine.Search(
			ctx,
			*query,
			*topK,
		)
		if err != nil {
			log.Fatalf("semantic search: %v", err)
		}

		if len(results) == 0 {
			fmt.Println("no results")
			return
		}

		for i, result := range results {
			fmt.Printf(
				"\n[%d] score=%.4f\n",
				i+1,
				result.Score,
			)
			fmt.Printf(
				"文件：%s\n标题：%s\n章节：%s\n",
				result.Chunk.Path,
				result.Chunk.Title,
				result.Chunk.Heading,
			)
			fmt.Printf("内容：%s\n", result.Chunk.Text)
		}

	default:
		log.Fatalf(
			"unknown action %q: use rebuild or search",
			*action,
		)
	}
}
