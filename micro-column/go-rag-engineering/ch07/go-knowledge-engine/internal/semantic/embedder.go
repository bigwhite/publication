package semantic

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type OpenAIEmbedder struct {
	BaseURL    string
	APIKey     string
	Model      string
	Dimensions int
	Client     *http.Client
}

func NewOpenAIEmbedder(
	baseURL, apiKey, model string,
) *OpenAIEmbedder {
	return &OpenAIEmbedder{
		BaseURL: strings.TrimRight(baseURL, "/"),
		APIKey:  apiKey,
		Model:   model,
		Client: &http.Client{
			Timeout: 60 * time.Second,
		},
	}
}

type embeddingRequest struct {
	Model      string   `json:"model"`
	Input      []string `json:"input"`
	Dimensions int      `json:"dimensions,omitempty"`
}

type embeddingResponse struct {
	Data []struct {
		Index     int       `json:"index"`
		Embedding []float32 `json:"embedding"`
	} `json:"data"`

	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

func (e *OpenAIEmbedder) Embed(
	ctx context.Context,
	texts []string,
) ([][]float32, error) {
	if len(texts) == 0 {
		return nil, nil
	}
	if e.BaseURL == "" {
		return nil, fmt.Errorf("embedding base URL is empty")
	}
	if e.Model == "" {
		return nil, fmt.Errorf("embedding model is empty")
	}

	reqBody, err := json.Marshal(embeddingRequest{
		Model:      e.Model,
		Input:      texts,
		Dimensions: e.Dimensions,
	})
	if err != nil {
		return nil, fmt.Errorf("marshal embedding request: %w", err)
	}

	endpoint := e.BaseURL + "/embeddings"

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		endpoint,
		bytes.NewReader(reqBody),
	)
	if err != nil {
		return nil, fmt.Errorf("create embedding request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	if e.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+e.APIKey)
	}

	client := e.Client
	if client == nil {
		client = http.DefaultClient
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("call embedding API: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
	if err != nil {
		return nil, fmt.Errorf("read embedding response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf(
			"embedding API returned HTTP %d: %s",
			resp.StatusCode,
			string(body),
		)
	}

	var result embeddingResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("decode embedding response: %w", err)
	}

	if result.Error != nil {
		return nil, fmt.Errorf(
			"embedding API error: %s",
			result.Error.Message,
		)
	}

	vectors := make([][]float32, len(texts))
	seen := make([]bool, len(texts))

	for _, item := range result.Data {
		if item.Index < 0 || item.Index >= len(texts) {
			return nil, fmt.Errorf(
				"embedding response contains invalid index %d",
				item.Index,
			)
		}
		if seen[item.Index] {
			return nil, fmt.Errorf(
				"embedding response contains duplicate index %d",
				item.Index,
			)
		}
		if len(item.Embedding) == 0 {
			return nil, fmt.Errorf(
				"embedding response contains empty vector at index %d",
				item.Index,
			)
		}

		vectors[item.Index] = item.Embedding
		seen[item.Index] = true
	}

	for i, ok := range seen {
		if !ok {
			return nil, fmt.Errorf(
				"embedding response is missing index %d",
				i,
			)
		}
	}

	return vectors, nil
}
