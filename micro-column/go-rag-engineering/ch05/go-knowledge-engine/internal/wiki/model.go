package wiki

import "sort"

// Document 表示知识网络中的一个 Markdown 节点。
type Document struct {
	Path    string   `json:"path"`
	Title   string   `json:"title"`
	Type    string   `json:"type,omitempty"`
	Aliases []string `json:"aliases,omitempty"`
	Tags    []string `json:"tags,omitempty"`
}

// Link 表示一条从源文档指向目标文档的 Wikilink。
type Link struct {
	Source       string `json:"source"`
	Target       string `json:"target"`
	Label        string `json:"label,omitempty"`
	Anchor       string `json:"anchor,omitempty"`
	ResolvedPath string `json:"resolved_path,omitempty"`
	Status       string `json:"status"`
}

const (
	LinkResolved   = "resolved"
	LinkUnresolved = "unresolved"
	LinkAmbiguous  = "ambiguous"
)

// Index 是一次扫描得到的知识关系索引。
type Index struct {
	Documents []Document `json:"documents"`
	Links     []Link     `json:"links"`

	// Backlinks 的 key 是目标文档路径，value 是引用它的源文档路径。
	Backlinks map[string][]string `json:"backlinks"`

	// Outgoing 的 key 是源文档路径，value 是该文档发出的链接。
	Outgoing map[string][]Link `json:"outgoing"`

	// docsByKey 用于根据规范化后的路径查找文档。
	docsByKey map[string]Document
}

// DocumentExists 判断指定路径是否对应知识库中的文档。
func (idx *Index) DocumentExists(path string) bool {
	_, ok := idx.docsByKey[normalizeKey(path)]
	return ok
}

// BacklinksOf 返回引用指定文档的其他文档路径。
func (idx *Index) BacklinksOf(path string) []string {
	doc, ok := idx.docsByKey[normalizeKey(path)]
	if !ok {
		return nil
	}

	return append([]string(nil), idx.Backlinks[doc.Path]...)
}

// OutgoingFrom 返回指定文档发出的链接。
func (idx *Index) OutgoingFrom(path string) []Link {
	doc, ok := idx.docsByKey[normalizeKey(path)]
	if !ok {
		return nil
	}

	return append([]Link(nil), idx.Outgoing[doc.Path]...)
}

// Orphans 返回没有任何入链的知识文档。
// 根目录 INDEX.md 是知识库入口，不作为孤立文档统计。
func (idx *Index) Orphans() []Document {
	var result []Document

	for _, doc := range idx.Documents {
		if doc.Path == "INDEX.md" {
			continue
		}

		if len(idx.Backlinks[doc.Path]) == 0 {
			result = append(result, doc)
		}
	}

	return result
}

// BrokenLinks 返回所有无法唯一解析的链接。
//
// unresolved 表示目标不存在。
// ambiguous 表示目标名称对应多个文档。
func (idx *Index) BrokenLinks() []Link {
	var result []Link

	for _, link := range idx.Links {
		if link.Status != LinkResolved {
			result = append(result, link)
		}
	}

	return result
}

// Related 返回指定文档的一跳关联文档。
//
// 结果包括：
// 1. 当前文档通过 Wikilink 引用的文档。
// 2. 通过 Backlink 引用当前文档的文档。
//
// 当前版本只查询一跳关系，不递归遍历整个知识网络。
func (idx *Index) Related(path string) []string {
	doc, ok := idx.docsByKey[normalizeKey(path)]
	if !ok {
		return nil
	}

	related := make(map[string]struct{})

	for _, link := range idx.Outgoing[doc.Path] {
		if link.Status == LinkResolved {
			related[link.ResolvedPath] = struct{}{}
		}
	}

	for _, source := range idx.Backlinks[doc.Path] {
		related[source] = struct{}{}
	}

	// 不将文档自身作为关联结果。
	delete(related, doc.Path)

	result := make([]string, 0, len(related))
	for path := range related {
		result = append(result, path)
	}

	sort.Strings(result)
	return result
}
