package semantic

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type QdrantClient struct {
	BaseURL string
	APIKey  string
	Client  *http.Client
}

func NewQdrantClient(
	baseURL, apiKey string,
) *QdrantClient {
	return &QdrantClient{
		BaseURL: strings.TrimRight(baseURL, "/"),
		APIKey:  apiKey,
		Client: &http.Client{
			Timeout: 60 * time.Second,
		},
	}
}

func (q *QdrantClient) request(
	ctx context.Context,
	method, path string,
	body any,
) ([]byte, error) {
	var reader io.Reader

	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("marshal Qdrant request: %w", err)
		}
		reader = bytes.NewReader(data)
	}

	req, err := http.NewRequestWithContext(
		ctx,
		method,
		q.BaseURL+path,
		reader,
	)
	if err != nil {
		return nil, fmt.Errorf("create Qdrant request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	if q.APIKey != "" {
		req.Header.Set("api-key", q.APIKey)
	}

	client := q.Client
	if client == nil {
		client = http.DefaultClient
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("call Qdrant: %w", err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
	if err != nil {
		return nil, fmt.Errorf("read Qdrant response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf(
			"Qdrant returned HTTP %d: %s",
			resp.StatusCode,
			string(data),
		)
	}

	return data, nil
}

func (q *QdrantClient) collectionPath(
	collection string,
) string {
	return "/collections/" + url.PathEscape(collection)
}

func (q *QdrantClient) RecreateCollection(
	ctx context.Context,
	collection string,
	dimension int,
) error {
	if collection == "" {
		return fmt.Errorf("collection name is empty")
	}
	if dimension <= 0 {
		return fmt.Errorf("vector dimension must be positive")
	}

	// 本方法用于教学环境的全量重建：
	// 删除已有集合，再创建新集合。
	// 生产环境不应直接对线上集合执行这一操作。
	path := q.collectionPath(collection)

	_, err := q.request(
		ctx,
		http.MethodDelete,
		path,
		nil,
	)
	if err != nil {
		// 集合不存在时，删除操作可能返回 404。
		// 这里允许继续创建集合。
		if !strings.Contains(err.Error(), "HTTP 404") {
			return fmt.Errorf("delete collection: %w", err)
		}
	}

	_, err = q.request(
		ctx,
		http.MethodPut,
		path,
		map[string]any{
			"vectors": map[string]any{
				"size":     dimension,
				"distance": "Cosine",
			},
		},
	)
	if err != nil {
		return fmt.Errorf("create collection: %w", err)
	}

	return nil
}

func (q *QdrantClient) Upsert(
	ctx context.Context,
	collection string,
	points []Point,
) error {
	if len(points) == 0 {
		return nil
	}

	path := q.collectionPath(collection) + "/points?wait=true"

	_, err := q.request(
		ctx,
		http.MethodPut,
		path,
		map[string]any{
			"points": points,
		},
	)
	if err != nil {
		return fmt.Errorf("upsert points: %w", err)
	}

	return nil
}

func (q *QdrantClient) Search(
	ctx context.Context,
	collection string,
	vector []float32,
	limit int,
) ([]SearchResult, error) {
	if len(vector) == 0 {
		return nil, fmt.Errorf("query vector is empty")
	}
	if limit <= 0 {
		limit = 5
	}

	path := q.collectionPath(collection) + "/points/search"

	body := map[string]any{
		"vector":       vector,
		"limit":        limit,
		"with_payload": true,
		"with_vectors": false,
	}

	data, err := q.request(
		ctx,
		http.MethodPost,
		path,
		body,
	)
	if err != nil {
		return nil, fmt.Errorf("search points: %w", err)
	}

	var response struct {
		Result []struct {
			ID      uint64         `json:"id"`
			Score   float32        `json:"score"`
			Payload map[string]any `json:"payload"`
		} `json:"result"`
	}

	if err := json.Unmarshal(data, &response); err != nil {
		return nil, fmt.Errorf("decode Qdrant search response: %w", err)
	}

	results := make([]SearchResult, 0, len(response.Result))

	for _, item := range response.Result {
		chunk := Chunk{
			ID:          item.ID,
			Path:        stringValue(item.Payload, "path"),
			Title:       stringValue(item.Payload, "title"),
			Heading:     stringValue(item.Payload, "heading"),
			Text:        stringValue(item.Payload, "text"),
			ContentHash: stringValue(item.Payload, "content_hash"),
		}

		results = append(results, SearchResult{
			Chunk: chunk,
			Score: item.Score,
		})
	}

	return results, nil
}

func stringValue(
	payload map[string]any,
	key string,
) string {
	if payload == nil {
		return ""
	}

	value, ok := payload[key]
	if !ok {
		return ""
	}

	text, _ := value.(string)
	return text
}
