package fulltext

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

const createFTS = `
CREATE VIRTUAL TABLE IF NOT EXISTS knowledge_fts USING fts5(
    path UNINDEXED,
    title,
    body,
    tags,
    tokenize = "unicode61 tokenchars '._/-'"
);
`

type Index struct {
	db *sql.DB
}

type document struct {
	Path  string
	Title string
	Body  string
	Tags  string
}

func Open(dbPath string) (*Index, error) {
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		return nil, fmt.Errorf("create index directory: %w", err)
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}

	// 本例将连接数限制为 1，避免教学示例中的并发写入复杂度。
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("ping sqlite: %w", err)
	}

	if _, err := db.ExecContext(ctx, createFTS); err != nil {
		db.Close()
		return nil, fmt.Errorf("create FTS5 table: %w", err)
	}

	return &Index{db: db}, nil
}

func (idx *Index) Close() error {
	return idx.db.Close()
}

// Rebuild 从 Markdown 文件全量重建全文索引。
// .curation、.index 等隐藏目录不会被当成知识文档。
func (idx *Index) Rebuild(ctx context.Context, root string) error {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return fmt.Errorf("resolve knowledge root: %w", err)
	}

	tx, err := idx.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin rebuild transaction: %w", err)
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `DELETE FROM knowledge_fts`); err != nil {
		return fmt.Errorf("clear old index: %w", err)
	}

	insertSQL := `
INSERT INTO knowledge_fts(path, title, body, tags)
VALUES (?, ?, ?, ?);
`
	stmt, err := tx.PrepareContext(ctx, insertSQL)
	if err != nil {
		return fmt.Errorf("prepare insert: %w", err)
	}
	defer stmt.Close()

	err = filepath.WalkDir(absRoot, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}

		if entry.IsDir() {
			if path != absRoot && strings.HasPrefix(entry.Name(), ".") {
				return filepath.SkipDir
			}
			return nil
		}

		if !strings.EqualFold(filepath.Ext(entry.Name()), ".md") {
			return nil
		}

		content, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("read %s: %w", path, err)
		}

		rel, err := filepath.Rel(absRoot, path)
		if err != nil {
			return fmt.Errorf("relative path for %s: %w", path, err)
		}

		doc := parseDocument(filepath.ToSlash(rel), string(content))

		if _, err := stmt.ExecContext(
			ctx,
			doc.Path,
			doc.Title,
			doc.Body,
			doc.Tags,
		); err != nil {
			return fmt.Errorf("index %s: %w", doc.Path, err)
		}

		return nil
	})
	if err != nil {
		return fmt.Errorf("walk knowledge root: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit rebuild: %w", err)
	}
	return nil
}

// Search 执行全文检索，并返回 BM25 排序后的结果。
func (idx *Index) Search(ctx context.Context, opts Options) ([]Result, error) {
	match, err := buildMatchQuery(opts)
	if err != nil {
		return nil, err
	}

	limit := opts.Limit
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	const querySQL = `
SELECT
    path,
    title,
    snippet(knowledge_fts, 2, '<mark>', '</mark>', '…', 24),
    bm25(knowledge_fts, 0.0, 8.0, 1.0, 4.0)
FROM knowledge_fts
WHERE knowledge_fts MATCH ?
ORDER BY 4
LIMIT ?;
`

	rows, err := idx.db.QueryContext(ctx, querySQL, match, limit)
	if err != nil {
		return nil, fmt.Errorf("execute full-text search: %w", err)
	}
	defer rows.Close()

	results := make([]Result, 0)
	for rows.Next() {
		var result Result
		if err := rows.Scan(
			&result.Path,
			&result.Title,
			&result.Snippet,
			&result.Score,
		); err != nil {
			return nil, fmt.Errorf("scan search result: %w", err)
		}
		results = append(results, result)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate search results: %w", err)
	}

	return results, nil
}

// parseDocument 解析本课程使用的简化 Markdown Front Matter。
// 支持 title: 标量、tags: [a, b] 和 tags: 多行列表。
// 它不是完整 YAML 解析器。
func parseDocument(path, content string) document {
	doc := document{
		Path:  path,
		Title: strings.TrimSuffix(filepath.Base(path), filepath.Ext(path)),
	}

	frontMatter, body := splitFrontMatter(content)
	doc.Body = strings.TrimSpace(body)

	if frontMatter == "" {
		return doc
	}

	var tags []string
	inTags := false

	for _, line := range strings.Split(frontMatter, "\n") {
		trimmed := strings.TrimSpace(line)

		if strings.HasPrefix(trimmed, "title:") {
			value := strings.TrimSpace(strings.TrimPrefix(trimmed, "title:"))
			doc.Title = unquote(value)
			inTags = false
			continue
		}

		if strings.HasPrefix(trimmed, "tags:") {
			inTags = true
			value := strings.TrimSpace(strings.TrimPrefix(trimmed, "tags:"))
			if strings.HasPrefix(value, "[") && strings.HasSuffix(value, "]") {
				value = strings.TrimSuffix(strings.TrimPrefix(value, "["), "]")
				for _, tag := range strings.Split(value, ",") {
					tag = unquote(strings.TrimSpace(tag))
					if tag != "" {
						tags = append(tags, tag)
					}
				}
				inTags = false
			}
			continue
		}

		if inTags && strings.HasPrefix(trimmed, "- ") {
			tag := unquote(strings.TrimSpace(strings.TrimPrefix(trimmed, "- ")))
			if tag != "" {
				tags = append(tags, tag)
			}
			continue
		}

		if trimmed != "" && !strings.HasPrefix(trimmed, "#") {
			inTags = false
		}
	}

	doc.Tags = strings.Join(tags, " ")
	return doc
}

func splitFrontMatter(content string) (string, string) {
	content = strings.TrimPrefix(content, "\uFEFF")
	content = strings.TrimLeft(content, "\r\n")

	if !strings.HasPrefix(content, "---\n") {
		return "", content
	}

	end := strings.Index(content[4:], "\n---")
	if end < 0 {
		return "", content
	}

	frontMatter := content[4 : 4+end]
	bodyStart := 4 + end + len("\n---")

	body := content[bodyStart:]
	body = strings.TrimPrefix(body, "\r\n")
	body = strings.TrimPrefix(body, "\n")

	return frontMatter, body
}

func unquote(s string) string {
	s = strings.TrimSpace(s)
	s = strings.Trim(s, `"'`)
	return s
}

// 保留 errors 导入，便于后续增量索引实现区分文件不存在等情况。
var _ = errors.Is
