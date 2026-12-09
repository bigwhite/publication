package semantic

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"strings"
	"unicode/utf8"
)

func ChunkMarkdown(
	path string,
	content string,
	maxRunes, overlap int,
) []Chunk {
	if maxRunes <= 0 {
		maxRunes = 800
	}
	if overlap < 0 {
		overlap = 0
	}
	if overlap >= maxRunes {
		overlap = maxRunes / 5
	}

	lines := strings.Split(
		strings.ReplaceAll(content, "\r\n", "\n"),
		"\n",
	)

	title := ""
	heading := ""
	var chunks []Chunk
	var paragraphs []string

	flush := func() {
		if len(paragraphs) == 0 {
			return
		}

		text := strings.TrimSpace(strings.Join(paragraphs, "\n\n"))
		paragraphs = nil

		if text == "" {
			return
		}

		parts := splitText(text, maxRunes, overlap)
		for _, part := range parts {
			part = strings.TrimSpace(part)
			if part == "" {
				continue
			}

			chunks = append(chunks, newChunk(
				path,
				title,
				heading,
				part,
			))
		}
	}

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)

		if level, headingText, ok := parseHeading(trimmed); ok {
			flush()

			if level == 1 && title == "" {
				title = headingText
			}
			heading = headingText
			continue
		}

		if trimmed == "" {
			flush()
			continue
		}

		paragraphs = append(paragraphs, line)
	}

	flush()

	if title == "" {
		title = path
	}

	return chunks
}

func parseHeading(line string) (int, string, bool) {
	if !strings.HasPrefix(line, "#") {
		return 0, "", false
	}

	level := 0
	for level < len(line) && line[level] == '#' {
		level++
	}

	if level < 1 || level > 6 {
		return 0, "", false
	}

	if len(line) > level && line[level] != ' ' && line[level] != '\t' {
		return 0, "", false
	}

	text := strings.TrimSpace(line[level:])
	text = strings.Trim(text, "#")
	text = strings.TrimSpace(text)

	if text == "" {
		return 0, "", false
	}

	return level, text, true
}

func splitText(text string, maxRunes, overlap int) []string {
	runes := []rune(text)
	if len(runes) <= maxRunes {
		return []string{text}
	}

	var result []string

	for start := 0; start < len(runes); {
		end := start + maxRunes
		if end > len(runes) {
			end = len(runes)
		}

		// 如果不是最后一块，尝试在句末或空白处切分。
		if end < len(runes) {
			cut := end
			minCut := start + maxRunes*3/4

			for i := end - 1; i >= minCut; i-- {
				if strings.ContainsRune("。！？.!?\n", runes[i]) {
					cut = i + 1
					break
				}
			}

			if cut == end {
				for i := end - 1; i >= minCut; i-- {
					if runes[i] == ' ' || runes[i] == '\t' {
						cut = i
						break
					}
				}
			}

			end = cut
		}

		if end <= start {
			end = start + maxRunes
			if end > len(runes) {
				end = len(runes)
			}
		}

		part := strings.TrimSpace(string(runes[start:end]))
		if part != "" {
			result = append(result, part)
		}

		if end >= len(runes) {
			break
		}

		next := end - overlap
		if next <= start {
			next = end
		}
		start = next
	}

	return result
}

func newChunk(
	path, title, heading, text string,
) Chunk {
	sum := sha256.Sum256([]byte(
		path + "\x00" + heading + "\x00" + text,
	))

	id := binary.BigEndian.Uint64(sum[:8])
	if id == 0 {
		id = 1
	}

	contentSum := sha256.Sum256([]byte(text))

	return Chunk{
		ID:          id,
		Path:        path,
		Title:       title,
		Heading:     heading,
		Text:        text,
		ContentHash: hex.EncodeToString(contentSum[:]),
	}
}

// utf8RuneCount 用于需要检查文本长度的测试和辅助逻辑。
func utf8RuneCount(s string) int {
	return utf8.RuneCountInString(s)
}
