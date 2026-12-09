package semantic

import "context"

type Chunk struct {
	ID          uint64
	Path        string
	Title       string
	Heading     string
	Text        string
	ContentHash string
}

type Point struct {
	ID      uint64         `json:"id"`
	Vector  []float32      `json:"vector"`
	Payload map[string]any `json:"payload"`
}

type SearchResult struct {
	Chunk Chunk
	Score float32
}

type Embedder interface {
	Embed(ctx context.Context, texts []string) ([][]float32, error)
}

type VectorStore interface {
	RecreateCollection(ctx context.Context, collection string, dimension int) error
	Upsert(ctx context.Context, collection string, points []Point) error
	Search(ctx context.Context, collection string, vector []float32, limit int) ([]SearchResult, error)
}

type Config struct {
	Root           string
	Collection     string
	EmbeddingModel string
	Dimension      int
	BatchSize      int
	ChunkSize      int
	ChunkOverlap   int
}
