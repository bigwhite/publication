package fulltext

import (
	"fmt"
	"strings"
)

// buildMatchQuery 将用户输入转换为受控的 FTS5 查询表达式。
// 普通模式将空白分隔的词项用 AND 连接；短语模式将整个输入作为短语。
func buildMatchQuery(opts Options) (string, error) {
	query := strings.TrimSpace(opts.Query)
	if query == "" {
		return "", fmt.Errorf("query cannot be empty")
	}

	var match string

	if opts.Phrase {
		match = quoteFTSTerm(query)
	} else {
		terms := strings.Fields(query)
		quoted := make([]string, 0, len(terms))
		for _, term := range terms {
			quoted = append(quoted, quoteFTSTerm(term))
		}
		match = strings.Join(quoted, " AND ")
	}

	switch opts.Scope {
	case "", "all":
		return match, nil
	case "title":
		return "title : " + match, nil
	case "tags":
		return "tags : " + match, nil
	default:
		return "", fmt.Errorf("unsupported scope %q", opts.Scope)
	}
}

// quoteFTSTerm 将输入转换为 FTS5 双引号短语。
// 双引号在 FTS5 短语中通过重复双引号转义。
func quoteFTSTerm(s string) string {
	return `"` + strings.ReplaceAll(s, `"`, `""`) + `"`
}
