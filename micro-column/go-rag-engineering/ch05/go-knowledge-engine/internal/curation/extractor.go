package curation

import (
	"context"
	"path/filepath"
	"strings"
)

// Extractor 将原始资料提炼为知识草稿。
//
// 后续可以通过实现该接口接入 LLM。
type Extractor interface {
	Extract(
		ctx context.Context,
		sourcePath string,
		content string,
	) (Draft, error)
}

// SimpleExtractor 是一个确定性教学提取器。
// 它不具备真正的语义理解能力。
type SimpleExtractor struct{}

func (SimpleExtractor) Extract(
	ctx context.Context,
	sourcePath string,
	content string,
) (Draft, error) {
	if err := ctx.Err(); err != nil {
		return Draft{}, err
	}

	body := stripFrontMatter(content)
	title := firstHeading(body)

	if title == "" {
		title = strings.TrimSuffix(
			filepath.Base(sourcePath),
			filepath.Ext(sourcePath),
		)
	}

	summary := firstParagraph(body)

	return Draft{
		Title:   title,
		Summary: summary,
		Body:    strings.TrimSpace(body),
	}, nil
}

func stripFrontMatter(content string) string {
	content = strings.TrimPrefix(content, "\uFEFF")
	content = strings.TrimLeft(content, "\n")

	if !strings.HasPrefix(content, "---\n") {
		return content
	}

	end := strings.Index(content[4:], "\n---\n")
	if end < 0 {
		return content
	}

	bodyStart := 4 + end + len("\n---\n")
	return content[bodyStart:]
}

func firstHeading(content string) string {
	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)

		if strings.HasPrefix(line, "# ") {
			return strings.TrimSpace(
				strings.TrimLeft(line, "#"),
			)
		}
	}

	return ""
}

func firstParagraph(content string) string {
	var lines []string
	started := false

	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)

		if strings.HasPrefix(line, "#") {
			if started {
				break
			}
			continue
		}

		if line == "" {
			if started {
				break
			}
			continue
		}

		started = true
		lines = append(lines, line)
	}

	summary := strings.Join(lines, " ")
	if len(summary) > 240 {
		summary = summary[:240] + "..."
	}

	return summary
}
