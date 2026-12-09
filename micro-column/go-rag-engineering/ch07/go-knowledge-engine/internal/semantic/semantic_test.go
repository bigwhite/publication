package semantic

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestParseHeading(t *testing.T) {
	tests := []struct {
		line  string
		level int
		text  string
		ok    bool
	}{
		{"# Architecture", 1, "Architecture", true},
		{"## Timeout Handling", 2, "Timeout Handling", true},
		{"### 故障排查", 3, "故障排查", true},
		{"#### Detail ####", 4, "Detail", true},
		{"not a heading", 0, "", false},
		{"####### Too Deep", 0, "", false},
		{"#NoSpace", 0, "", false},
	}

	for _, tt := range tests {
		level, text, ok := parseHeading(tt.line)

		if level != tt.level {
			t.Errorf(
				"%q: level = %d, want %d",
				tt.line,
				level,
				tt.level,
			)
		}
		if text != tt.text {
			t.Errorf(
				"%q: text = %q, want %q",
				tt.line,
				text,
				tt.text,
			)
		}
		if ok != tt.ok {
			t.Errorf(
				"%q: ok = %v, want %v",
				tt.line,
				ok,
				tt.ok,
			)
		}
	}
}

func TestChunkMarkdown(t *testing.T) {
	content := `# 订单服务

订单服务负责处理用户订单。

## 超时处理

当下游服务响应超时时，订单服务需要执行重试。

## 故障恢复

故障恢复流程需要记录必要的上下文。
`

	chunks := ChunkMarkdown(
		"engineering/order.md",
		content,
		40,
		5,
	)

	if len(chunks) == 0 {
		t.Fatal("expected chunks, got none")
	}

	for _, chunk := range chunks {
		if chunk.Path != "engineering/order.md" {
			t.Errorf("unexpected path: %s", chunk.Path)
		}
		if chunk.Title != "订单服务" {
			t.Errorf("unexpected title: %s", chunk.Title)
		}
		if chunk.ID == 0 {
			t.Error("chunk ID should not be zero")
		}
		if chunk.ContentHash == "" {
			t.Error("content hash should not be empty")
		}
		if !utf8.ValidString(chunk.Text) {
			t.Error("chunk contains invalid UTF-8")
		}
	}
}

func TestChunkMarkdownStableID(t *testing.T) {
	content := `# Timeout

订单服务发生超时后，需要记录请求上下文。
`

	first := ChunkMarkdown(
		"incidents/timeout.md",
		content,
		100,
		10,
	)
	second := ChunkMarkdown(
		"incidents/timeout.md",
		content,
		100,
		10,
	)

	if len(first) != len(second) {
		t.Fatalf(
			"chunk count mismatch: %d != %d",
			len(first),
			len(second),
		)
	}

	for i := range first {
		if first[i].ID != second[i].ID {
			t.Errorf(
				"chunk %d has unstable ID",
				i,
			)
		}
	}
}

func TestSplitText(t *testing.T) {
	text := strings.Repeat("Go 语言知识检索。", 30)

	parts := splitText(text, 50, 5)
	if len(parts) < 2 {
		t.Fatalf("expected multiple parts, got %d", len(parts))
	}

	for i, part := range parts {
		if part == "" {
			t.Errorf("part %d is empty", i)
		}
		if utf8.RuneCountInString(part) > 50 {
			t.Errorf(
				"part %d exceeds max runes: %d",
				i,
				utf8.RuneCountInString(part),
			)
		}
	}
}
