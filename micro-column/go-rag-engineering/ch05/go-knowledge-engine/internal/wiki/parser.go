package wiki

import (
	"path/filepath"
	"regexp"
	"strings"
)

var (
	wikilinkPattern = regexp.MustCompile(
		`\[\[([^\]]+)\]\]`,
	)

	headingPattern = regexp.MustCompile(
		`(?m)^#\s+(.+?)\s*#*\s*$`,
	)

	inlineCodePattern = regexp.MustCompile(
		"`[^`]*`",
	)
)

// rawLink 是尚未解析目标路径的 Wikilink。
type rawLink struct {
	Target string
	Label  string
	Anchor string
}

// parseDocument 解析 Markdown 文档的元数据和 Wikilinks。
func parseDocument(path string, content string) (Document, []rawLink) {
	content = strings.ReplaceAll(content, "\r\n", "\n")

	frontMatter, body := splitFrontMatter(content)
	properties := parseProperties(frontMatter)

	title := firstValue(properties["title"])

	if title == "" {
		match := headingPattern.FindStringSubmatch(body)
		if len(match) == 2 {
			title = strings.TrimSpace(match[1])
		}
	}

	if title == "" {
		title = strings.TrimSuffix(
			filepath.Base(path),
			filepath.Ext(path),
		)
	}

	doc := Document{
		Path:    path,
		Title:   title,
		Type:    firstValue(properties["type"]),
		Aliases: properties["aliases"],
		Tags:    properties["tags"],
	}

	links := parseWikilinks(stripCode(body))
	return doc, links
}

// splitFrontMatter 提取文件开头的 YAML Front Matter。
//
// 本实现只识别以 --- 开始、以 --- 结束的简单 Front Matter。
// 为兼容编辑器和测试 fixture 产生的文件，允许开头存在空行。
func splitFrontMatter(content string) (string, string) {
	// 去除 UTF-8 BOM。
	content = strings.TrimPrefix(content, "\uFEFF")

	// 允许 Front Matter 前存在空行。
	content = strings.TrimLeft(content, "\n")

	if !strings.HasPrefix(content, "---\n") {
		return "", content
	}

	end := strings.Index(content[4:], "\n---\n")
	if end < 0 {
		return "", content
	}

	frontMatter := content[4 : 4+end]
	bodyStart := 4 + end + len("\n---\n")

	return frontMatter, content[bodyStart:]
}

// parseProperties 解析本讲需要的简单 YAML 属性。
//
// 支持：
//
//	title: Some title
//	aliases: [alias-a, alias-b]
//	aliases:
//	  - alias-a
//	  - alias-b
//
// 它不是完整的 YAML Parser。
func parseProperties(raw string) map[string][]string {
	result := make(map[string][]string)
	currentListKey := ""

	for _, line := range strings.Split(raw, "\n") {
		trimmed := strings.TrimSpace(line)

		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}

		if strings.HasPrefix(trimmed, "- ") && currentListKey != "" {
			value := cleanPropertyValue(
				strings.TrimSpace(strings.TrimPrefix(trimmed, "- ")),
			)
			if value != "" {
				result[currentListKey] = append(
					result[currentListKey],
					value,
				)
			}
			continue
		}

		key, value, ok := strings.Cut(trimmed, ":")
		if !ok {
			currentListKey = ""
			continue
		}

		key = strings.ToLower(strings.TrimSpace(key))
		value = strings.TrimSpace(value)

		if value == "" {
			currentListKey = key
			continue
		}

		currentListKey = ""

		values := parsePropertyValues(value)
		result[key] = append(result[key], values...)
	}

	return result
}

// parsePropertyValues 解析单值或简单的方括号列表。
func parsePropertyValues(value string) []string {
	value = strings.TrimSpace(value)

	if strings.HasPrefix(value, "[") &&
		strings.HasSuffix(value, "]") {
		value = strings.TrimSpace(value[1 : len(value)-1])

		if value == "" {
			return nil
		}

		parts := strings.Split(value, ",")
		result := make([]string, 0, len(parts))

		for _, part := range parts {
			part = cleanPropertyValue(part)
			if part != "" {
				result = append(result, part)
			}
		}

		return result
	}

	value = cleanPropertyValue(value)
	if value == "" {
		return nil
	}

	return []string{value}
}

func cleanPropertyValue(value string) string {
	value = strings.TrimSpace(value)
	value = strings.Trim(value, `"'`)
	return strings.TrimSpace(value)
}

func firstValue(values []string) string {
	if len(values) == 0 {
		return ""
	}

	return values[0]
}

// stripCode 移除围栏代码块和简单的行内代码。
//
// 这样可以避免代码示例中的 [[Page]] 被误认为真实链接。
func stripCode(content string) string {
	var builder strings.Builder

	inFence := false

	for _, line := range strings.Split(content, "\n") {
		trimmed := strings.TrimSpace(line)

		if strings.HasPrefix(trimmed, "```") ||
			strings.HasPrefix(trimmed, "~~~") {
			inFence = !inFence
			continue
		}

		if inFence {
			continue
		}

		line = inlineCodePattern.ReplaceAllString(line, "")
		builder.WriteString(line)
		builder.WriteByte('\n')
	}

	return builder.String()
}

// parseWikilinks 提取文档中的 Wikilink。
func parseWikilinks(content string) []rawLink {
	matches := wikilinkPattern.FindAllStringSubmatch(content, -1)

	var links []rawLink

	for _, match := range matches {
		if len(match) != 2 {
			continue
		}

		raw := strings.TrimSpace(match[1])
		if raw == "" {
			continue
		}

		parts := strings.SplitN(raw, "|", 2)

		target := strings.TrimSpace(parts[0])
		label := ""

		if len(parts) == 2 {
			label = strings.TrimSpace(parts[1])
		}

		// 当前版本不处理 [[#当前文档标题]] 这种自引用锚点。
		if target == "" || strings.HasPrefix(target, "#") {
			continue
		}

		targetParts := strings.SplitN(target, "#", 2)

		page := strings.TrimSpace(targetParts[0])
		anchor := ""

		if len(targetParts) == 2 {
			anchor = strings.TrimSpace(targetParts[1])
		}

		if page == "" {
			continue
		}

		links = append(links, rawLink{
			Target: page,
			Label:  label,
			Anchor: anchor,
		})
	}

	return links
}
