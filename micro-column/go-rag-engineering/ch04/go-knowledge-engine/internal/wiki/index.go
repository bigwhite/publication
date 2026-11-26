package wiki

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Build 扫描知识库目录，构建 Wiki 关系索引。
func Build(root string) (*Index, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, fmt.Errorf("resolve knowledge root: %w", err)
	}

	real, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return nil, fmt.Errorf("resolve knowledge root symlink: %w", err)
	}

	info, err := os.Stat(real)
	if err != nil {
		return nil, fmt.Errorf("stat knowledge root: %w", err)
	}

	if !info.IsDir() {
		return nil, fmt.Errorf("knowledge root is not a directory: %s", real)
	}

	idx := &Index{
		Backlinks: make(map[string][]string),
		Outgoing:  make(map[string][]Link),
		docsByKey: make(map[string]Document),
	}

	// 第一阶段：扫描 Markdown 文件并解析文档元数据。
	var allRawLinks = make(map[string][]rawLink)

	err = filepath.WalkDir(real, func(
		path string,
		entry fs.DirEntry,
		walkErr error,
	) error {
		if walkErr != nil {
			return walkErr
		}

		// 不跟随符号链接。
		if entry.Type()&os.ModeSymlink != 0 {
			return nil
		}

		if entry.IsDir() {
			return nil
		}

		if !strings.EqualFold(filepath.Ext(entry.Name()), ".md") {
			return nil
		}

		rel, err := filepath.Rel(real, path)
		if err != nil {
			return err
		}

		rel = filepath.ToSlash(rel)

		content, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("read %s: %w", rel, err)
		}

		doc, links := parseDocument(rel, string(content))

		idx.Documents = append(idx.Documents, doc)
		idx.docsByKey[normalizeKey(rel)] = doc
		allRawLinks[rel] = links

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("scan knowledge directory: %w", err)
	}

	sort.Slice(idx.Documents, func(i, j int) bool {
		return idx.Documents[i].Path < idx.Documents[j].Path
	})

	// 第二阶段：为路径、文件名、标题和别名建立名称索引。
	resolver := make(map[string]map[string]struct{})

	for _, doc := range idx.Documents {
		addName(resolver, doc.Path, doc.Path)

		withoutExt := strings.TrimSuffix(
			doc.Path,
			filepath.Ext(doc.Path),
		)

		addName(resolver, withoutExt, doc.Path)

		base := strings.TrimSuffix(
			filepath.Base(doc.Path),
			filepath.Ext(doc.Path),
		)

		addName(resolver, base, doc.Path)
		addName(resolver, doc.Title, doc.Path)

		for _, alias := range doc.Aliases {
			addName(resolver, alias, doc.Path)
		}
	}

	// 第三阶段：解析 Wikilink，并构建出链和反向链接。
	for _, doc := range idx.Documents {
		for _, raw := range allRawLinks[doc.Path] {
			resolvedPath, status := resolveTarget(
				raw.Target,
				resolver,
			)

			link := Link{
				Source:       doc.Path,
				Target:       raw.Target,
				Label:        raw.Label,
				Anchor:       raw.Anchor,
				ResolvedPath: resolvedPath,
				Status:       status,
			}

			idx.Links = append(idx.Links, link)
			idx.Outgoing[doc.Path] = append(
				idx.Outgoing[doc.Path],
				link,
			)

			if status == LinkResolved {
				idx.Backlinks[resolvedPath] = append(
					idx.Backlinks[resolvedPath],
					doc.Path,
				)
			}
		}
	}

	// 去重并排序反向链接，保证结果稳定。
	for path, sources := range idx.Backlinks {
		idx.Backlinks[path] = uniqueSorted(sources)
	}

	sort.Slice(idx.Links, func(i, j int) bool {
		if idx.Links[i].Source == idx.Links[j].Source {
			if idx.Links[i].Target == idx.Links[j].Target {
				return idx.Links[i].Label < idx.Links[j].Label
			}

			return idx.Links[i].Target < idx.Links[j].Target
		}

		return idx.Links[i].Source < idx.Links[j].Source
	})

	return idx, nil
}

// addName 将一个名称映射到文档路径集合。
//
// 同名文档不会被覆盖，而是保留多个候选路径，
// 以便后续识别 ambiguous 链接。
func addName(
	resolver map[string]map[string]struct{},
	name string,
	path string,
) {
	key := normalizeKey(name)
	if key == "" {
		return
	}

	if resolver[key] == nil {
		resolver[key] = make(map[string]struct{})
	}

	resolver[key][path] = struct{}{}
}

// resolveTarget 将 Wikilink 目标解析为实际文档路径。
func resolveTarget(
	target string,
	resolver map[string]map[string]struct{},
) (string, string) {
	candidates := resolver[normalizeKey(target)]

	switch len(candidates) {
	case 0:
		return "", LinkUnresolved

	case 1:
		for path := range candidates {
			return path, LinkResolved
		}

	default:
		return "", LinkAmbiguous
	}

	return "", LinkUnresolved
}

// normalizeKey 规范化路径或文档名称。
//
// 当前版本不区分大小写，并将反斜杠转换为正斜杠。
func normalizeKey(value string) string {
	value = strings.TrimSpace(value)
	value = strings.ReplaceAll(value, "\\", "/")

	value = strings.TrimPrefix(value, "./")
	value = strings.TrimSuffix(value, "/")

	if strings.EqualFold(filepath.Ext(value), ".md") {
		value = value[:len(value)-len(filepath.Ext(value))]
	}

	return strings.ToLower(value)
}

func uniqueSorted(values []string) []string {
	set := make(map[string]struct{}, len(values))

	for _, value := range values {
		set[value] = struct{}{}
	}

	result := make([]string, 0, len(set))
	for value := range set {
		result = append(result, value)
	}

	sort.Strings(result)
	return result
}
