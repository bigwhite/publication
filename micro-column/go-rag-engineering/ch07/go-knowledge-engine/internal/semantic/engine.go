package semantic

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Engine struct {
	Config   Config
	Embedder Embedder
	Store    VectorStore
}

func NewEngine(
	config Config,
	embedder Embedder,
	store VectorStore,
) *Engine {
	return &Engine{
		Config:   config,
		Embedder: embedder,
		Store:    store,
	}
}

func (e *Engine) Build(
	ctx context.Context,
) error {
	if e.Embedder == nil {
		return fmt.Errorf("embedder is nil")
	}
	if e.Store == nil {
		return fmt.Errorf("vector store is nil")
	}
	if e.Config.Root == "" {
		return fmt.Errorf("knowledge root is empty")
	}
	if e.Config.Collection == "" {
		return fmt.Errorf("collection name is empty")
	}
	if e.Config.Dimension <= 0 {
		return fmt.Errorf("embedding dimension must be positive")
	}

	batchSize := e.Config.BatchSize
	if batchSize <= 0 {
		batchSize = 32
	}

	chunkSize := e.Config.ChunkSize
	if chunkSize <= 0 {
		chunkSize = 800
	}

	chunkOverlap := e.Config.ChunkOverlap
	if chunkOverlap < 0 {
		chunkOverlap = 0
	}

	var chunks []Chunk

	err := filepath.WalkDir(
		e.Config.Root,
		func(path string, entry os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.IsDir() {
				return nil
			}
			if entry.Type()&os.ModeSymlink != 0 {
				return nil
			}
			if !strings.EqualFold(
				filepath.Ext(entry.Name()),
				".md",
			) {
				return nil
			}

			relative, err := filepath.Rel(e.Config.Root, path)
			if err != nil {
				return err
			}

			content, err := os.ReadFile(path)
			if err != nil {
				return fmt.Errorf(
					"read %s: %w",
					relative,
					err,
				)
			}

			documentChunks := ChunkMarkdown(
				filepath.ToSlash(relative),
				string(content),
				chunkSize,
				chunkOverlap,
			)

			chunks = append(chunks, documentChunks...)
			return nil
		},
	)
	if err != nil {
		return fmt.Errorf("walk knowledge directory: %w", err)
	}

	if len(chunks) == 0 {
		return fmt.Errorf(
			"no Markdown chunks found under %s",
			e.Config.Root,
		)
	}

	if err := e.Store.RecreateCollection(
		ctx,
		e.Config.Collection,
		e.Config.Dimension,
	); err != nil {
		return fmt.Errorf("recreate vector collection: %w", err)
	}

	for start := 0; start < len(chunks); start += batchSize {
		end := start + batchSize
		if end > len(chunks) {
			end = len(chunks)
		}

		batch := chunks[start:end]
		texts := make([]string, len(batch))

		for i, chunk := range batch {
			texts[i] = chunk.Text
		}

		vectors, err := e.Embedder.Embed(ctx, texts)
		if err != nil {
			return fmt.Errorf(
				"embed batch starting at %d: %w",
				start,
				err,
			)
		}

		if len(vectors) != len(batch) {
			return fmt.Errorf(
				"embedding count mismatch: got %d, want %d",
				len(vectors),
				len(batch),
			)
		}

		points := make([]Point, len(batch))

		for i, chunk := range batch {
			if len(vectors[i]) != e.Config.Dimension {
				return fmt.Errorf(
					"vector dimension mismatch for chunk %d: got %d, want %d",
					chunk.ID,
					len(vectors[i]),
					e.Config.Dimension,
				)
			}

			points[i] = Point{
				ID:     chunk.ID,
				Vector: vectors[i],
				Payload: map[string]any{
					"path":         chunk.Path,
					"title":        chunk.Title,
					"heading":      chunk.Heading,
					"text":         chunk.Text,
					"content_hash": chunk.ContentHash,
					"model":        e.Config.EmbeddingModel,
				},
			}
		}

		if err := e.Store.Upsert(
			ctx,
			e.Config.Collection,
			points,
		); err != nil {
			return fmt.Errorf(
				"upsert batch starting at %d: %w",
				start,
				err,
			)
		}
	}

	return nil
}

func (e *Engine) Search(
	ctx context.Context,
	query string,
	limit int,
) ([]SearchResult, error) {
	if e.Embedder == nil {
		return nil, fmt.Errorf("embedder is nil")
	}
	if e.Store == nil {
		return nil, fmt.Errorf("vector store is nil")
	}
	if strings.TrimSpace(query) == "" {
		return nil, fmt.Errorf("query is empty")
	}

	vectors, err := e.Embedder.Embed(
		ctx,
		[]string{query},
	)
	if err != nil {
		return nil, fmt.Errorf("embed query: %w", err)
	}

	if len(vectors) != 1 {
		return nil, fmt.Errorf(
			"expected one query vector, got %d",
			len(vectors),
		)
	}

	if len(vectors[0]) != e.Config.Dimension {
		return nil, fmt.Errorf(
			"query vector dimension mismatch: got %d, want %d",
			len(vectors[0]),
			e.Config.Dimension,
		)
	}

	return e.Store.Search(
		ctx,
		e.Config.Collection,
		vectors[0],
		limit,
	)
}
