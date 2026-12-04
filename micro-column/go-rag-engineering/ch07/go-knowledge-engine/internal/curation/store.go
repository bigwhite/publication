package curation

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
)

const similarityThreshold = 0.20

// Store 管理知识候选、审核和正式文件写入。
type Store struct {
	root        string
	curationDir string
}

// NewStore 打开知识库并初始化 Curation 工作目录。
func NewStore(root string) (*Store, error) {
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
		return nil, fmt.Errorf("knowledge root is not a directory")
	}

	curationDir := filepath.Join(real, ".curation")

	for _, dir := range []string{
		filepath.Join(curationDir, "proposals"),
		filepath.Join(curationDir, "history"),
	} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, fmt.Errorf("create curation directory: %w", err)
		}
	}

	return &Store{
		root:        real,
		curationDir: curationDir,
	}, nil
}

// Propose 从原始资料生成一份待审核的知识候选。
func (s *Store) Propose(
	ctx context.Context,
	sourceRoot string,
	sourcePath string,
	extractor Extractor,
) (Candidate, error) {
	if extractor == nil {
		return Candidate{}, fmt.Errorf("nil extractor")
	}

	sourceAbs, err := filepath.Abs(sourceRoot)
	if err != nil {
		return Candidate{}, fmt.Errorf("resolve source root: %w", err)
	}

	sourceReal, err := filepath.EvalSymlinks(sourceAbs)
	if err != nil {
		return Candidate{}, fmt.Errorf("resolve source root symlink: %w", err)
	}

	sourceInfo, err := os.Stat(sourceReal)
	if err != nil {
		return Candidate{}, fmt.Errorf("stat source root: %w", err)
	}

	if !sourceInfo.IsDir() {
		return Candidate{}, fmt.Errorf("source root is not a directory")
	}

	if filepath.IsAbs(sourcePath) {
		return Candidate{}, fmt.Errorf("absolute source path is not allowed")
	}

	cleanSource := filepath.Clean(sourcePath)
	if cleanSource == "." || cleanSource == ".." ||
		strings.HasPrefix(cleanSource, ".."+string(filepath.Separator)) {
		return Candidate{}, fmt.Errorf("invalid source path")
	}

	fullSource := filepath.Join(sourceReal, cleanSource)

	realSource, err := filepath.EvalSymlinks(fullSource)
	if err != nil {
		return Candidate{}, fmt.Errorf("resolve source file: %w", err)
	}

	rel, err := filepath.Rel(sourceReal, realSource)
	if err != nil || rel == ".." ||
		strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return Candidate{}, fmt.Errorf("source path outside source root")
	}

	info, err := os.Stat(realSource)
	if err != nil {
		return Candidate{}, fmt.Errorf("stat source file: %w", err)
	}

	if !info.Mode().IsRegular() {
		return Candidate{}, fmt.Errorf("source is not a regular file")
	}

	if !strings.EqualFold(filepath.Ext(realSource), ".md") {
		return Candidate{}, fmt.Errorf("only markdown sources are supported")
	}

	content, err := os.ReadFile(realSource)
	if err != nil {
		return Candidate{}, fmt.Errorf("read source: %w", err)
	}

	sourcePath = filepath.ToSlash(rel)

	draft, err := extractor.Extract(ctx, sourcePath, string(content))
	if err != nil {
		return Candidate{}, fmt.Errorf("extract knowledge draft: %w", err)
	}

	draft.Title = strings.TrimSpace(draft.Title)
	draft.Summary = strings.TrimSpace(draft.Summary)
	draft.Body = strings.TrimSpace(draft.Body)

	if draft.Title == "" {
		return Candidate{}, fmt.Errorf("draft title is empty")
	}

	if draft.Body == "" {
		return Candidate{}, fmt.Errorf("draft body is empty")
	}

	normalized := normalizeText(draft.Body)
	fingerprint := hashString(normalized)

	idInput := sourcePath + "\n" + fingerprint
	id := hashString(idInput)[:12]

	similar, err := s.findSimilar(draft.Body)
	if err != nil {
		return Candidate{}, err
	}

	candidate := Candidate{
		ID:          id,
		SourcePath:  sourcePath,
		Title:       draft.Title,
		Summary:     draft.Summary,
		Content:     buildMarkdown(draft, sourcePath, fingerprint),
		Fingerprint: fingerprint,
		Similar:     similar,
		Status:      StatusPending,
		CreatedAt:   time.Now().UTC(),
	}

	if err := s.saveCandidate(candidate); err != nil {
		return Candidate{}, err
	}

	return candidate, nil
}

// List 返回全部候选，按创建时间排序。
func (s *Store) List() ([]Candidate, error) {
	dir := filepath.Join(s.curationDir, "proposals")

	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("read proposals: %w", err)
	}

	var candidates []Candidate

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}

		path := filepath.Join(dir, entry.Name())
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("read candidate %s: %w", entry.Name(), err)
		}

		var candidate Candidate
		if err := json.Unmarshal(data, &candidate); err != nil {
			return nil, fmt.Errorf("decode candidate %s: %w", entry.Name(), err)
		}

		candidates = append(candidates, candidate)
	}

	sort.Slice(candidates, func(i, j int) bool {
		if candidates[i].CreatedAt.Equal(candidates[j].CreatedAt) {
			return candidates[i].ID < candidates[j].ID
		}
		return candidates[i].CreatedAt.Before(candidates[j].CreatedAt)
	})

	return candidates, nil
}

// Approve 批准候选，并将其写入正式知识库。
//
// 如果目标文件已经存在，必须显式传入 replace=true。
// 替换之前会备份原文件。
func (s *Store) Approve(
	id string,
	targetPath string,
	replace bool,
) (Candidate, error) {
	candidate, err := s.loadCandidate(id)
	if err != nil {
		return Candidate{}, err
	}

	if candidate.Status != StatusPending {
		return Candidate{}, fmt.Errorf(
			"candidate is not pending: %s",
			candidate.Status,
		)
	}

	if targetPath == "" {
		targetPath = filepath.ToSlash(
			filepath.Join("topics", candidate.ID+".md"),
		)
	}

	fullTarget, cleanTarget, err := s.resolveTarget(targetPath)
	if err != nil {
		return Candidate{}, err
	}

	if err := os.MkdirAll(filepath.Dir(fullTarget), 0o755); err != nil {
		return Candidate{}, fmt.Errorf("create target directory: %w", err)
	}

	var beforeHash string

	if data, err := os.ReadFile(fullTarget); err == nil {
		if !replace {
			return Candidate{}, fmt.Errorf(
				"target already exists; explicit replace is required",
			)
		}

		beforeHash = hashString(string(data))

		backupName := time.Now().UTC().Format("20060102T150405.000000000Z") +
			"-" + filepath.Base(fullTarget) + ".bak"

		backupPath := filepath.Join(
			s.curationDir,
			"history",
			backupName,
		)

		if err := atomicWrite(backupPath, data); err != nil {
			return Candidate{}, fmt.Errorf("backup target: %w", err)
		}
	} else if !os.IsNotExist(err) {
		return Candidate{}, fmt.Errorf("read target: %w", err)
	}

	if err := atomicWrite(fullTarget, []byte(candidate.Content)); err != nil {
		return Candidate{}, fmt.Errorf("write target: %w", err)
	}

	afterHash := hashString(candidate.Content)

	record := ChangeRecord{
		Timestamp:   time.Now().UTC(),
		CandidateID: candidate.ID,
		Action:      "approved",
		SourcePath:  candidate.SourcePath,
		TargetPath:  cleanTarget,
		BeforeHash:  beforeHash,
		AfterHash:   afterHash,
	}

	if err := s.appendChange(record); err != nil {
		return Candidate{}, err
	}

	candidate.Status = StatusApproved
	candidate.TargetPath = cleanTarget

	if err := s.saveCandidate(candidate); err != nil {
		return Candidate{}, err
	}

	return candidate, nil
}

// Reject 拒绝候选，并记录拒绝原因。
func (s *Store) Reject(id string, reason string) (Candidate, error) {
	candidate, err := s.loadCandidate(id)
	if err != nil {
		return Candidate{}, err
	}

	if candidate.Status != StatusPending {
		return Candidate{}, fmt.Errorf(
			"candidate is not pending: %s",
			candidate.Status,
		)
	}

	candidate.Status = StatusRejected
	candidate.Reason = strings.TrimSpace(reason)

	record := ChangeRecord{
		Timestamp:   time.Now().UTC(),
		CandidateID: candidate.ID,
		Action:      "rejected",
		SourcePath:  candidate.SourcePath,
		Reason:      candidate.Reason,
	}

	if err := s.appendChange(record); err != nil {
		return Candidate{}, err
	}

	if err := s.saveCandidate(candidate); err != nil {
		return Candidate{}, err
	}

	return candidate, nil
}

func (s *Store) findSimilar(body string) ([]Similarity, error) {
	candidateTokens := tokenize(body)
	candidateFingerprint := hashString(normalizeText(body))

	var results []Similarity

	err := filepath.WalkDir(s.root, func(
		path string,
		entry fs.DirEntry,
		walkErr error,
	) error {
		if walkErr != nil {
			return walkErr
		}

		if entry.IsDir() {
			if path != s.root && entry.Name() == ".curation" {
				return filepath.SkipDir
			}
			return nil
		}

		if entry.Type()&os.ModeSymlink != 0 {
			return nil
		}

		if !strings.EqualFold(filepath.Ext(entry.Name()), ".md") {
			return nil
		}

		if strings.EqualFold(entry.Name(), "INDEX.md") {
			return nil
		}

		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}

		existingTokens := tokenize(stripFrontMatter(string(content)))
		score := jaccard(candidateTokens, existingTokens)

		existingFingerprint := hashString(
			normalizeText(stripFrontMatter(string(content))),
		)

		exact := candidateFingerprint == existingFingerprint

		if exact || score >= similarityThreshold {
			rel, err := filepath.Rel(s.root, path)
			if err != nil {
				return err
			}

			results = append(results, Similarity{
				Path:  filepath.ToSlash(rel),
				Score: score,
				Exact: exact,
			})
		}

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("scan similar documents: %w", err)
	}

	sort.Slice(results, func(i, j int) bool {
		if results[i].Exact != results[j].Exact {
			return results[i].Exact
		}
		if results[i].Score == results[j].Score {
			return results[i].Path < results[j].Path
		}
		return results[i].Score > results[j].Score
	})

	if len(results) > 5 {
		results = results[:5]
	}

	return results, nil
}

func (s *Store) resolveTarget(name string) (string, string, error) {
	if name == "" || filepath.IsAbs(name) {
		return "", "", fmt.Errorf("invalid target path")
	}

	clean := filepath.Clean(name)

	if clean == "." || clean == ".." ||
		strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return "", "", fmt.Errorf("target outside knowledge root")
	}

	if !strings.EqualFold(filepath.Ext(clean), ".md") {
		return "", "", fmt.Errorf("target must be a markdown file")
	}

	if filepath.Clean(clean) == ".curation" ||
		strings.HasPrefix(clean, ".curation"+string(filepath.Separator)) {
		return "", "", fmt.Errorf("target cannot be inside .curation")
	}

	full := filepath.Join(s.root, clean)
	rel, err := filepath.Rel(s.root, full)
	if err != nil || rel == ".." ||
		strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", "", fmt.Errorf("target outside knowledge root")
	}

	return full, filepath.ToSlash(clean), nil
}

func (s *Store) loadCandidate(id string) (Candidate, error) {
	if id == "" || strings.ContainsAny(id, `/\`) {
		return Candidate{}, fmt.Errorf("invalid candidate id")
	}

	path := filepath.Join(
		s.curationDir,
		"proposals",
		id+".json",
	)

	data, err := os.ReadFile(path)
	if err != nil {
		return Candidate{}, fmt.Errorf("read candidate: %w", err)
	}

	var candidate Candidate
	if err := json.Unmarshal(data, &candidate); err != nil {
		return Candidate{}, fmt.Errorf("decode candidate: %w", err)
	}

	if candidate.ID != id {
		return Candidate{}, fmt.Errorf("candidate id mismatch")
	}

	return candidate, nil
}

func (s *Store) saveCandidate(candidate Candidate) error {
	data, err := json.MarshalIndent(candidate, "", "  ")
	if err != nil {
		return fmt.Errorf("encode candidate: %w", err)
	}

	path := filepath.Join(
		s.curationDir,
		"proposals",
		candidate.ID+".json",
	)

	if err := atomicWrite(path, data); err != nil {
		return fmt.Errorf("save candidate: %w", err)
	}

	return nil
}

func (s *Store) appendChange(record ChangeRecord) error {
	path := filepath.Join(s.curationDir, "changes.jsonl")

	file, err := os.OpenFile(
		path,
		os.O_CREATE|os.O_APPEND|os.O_WRONLY,
		0o644,
	)
	if err != nil {
		return fmt.Errorf("open change log: %w", err)
	}
	defer file.Close()

	if err := json.NewEncoder(file).Encode(record); err != nil {
		return fmt.Errorf("append change log: %w", err)
	}

	return nil
}

func buildMarkdown(
	draft Draft,
	sourcePath string,
	fingerprint string,
) string {
	var builder strings.Builder

	builder.WriteString("---\n")
	builder.WriteString("title: ")
	builder.WriteString(strconv.Quote(draft.Title))
	builder.WriteByte('\n')
	builder.WriteString("source: ")
	builder.WriteString(strconv.Quote(sourcePath))
	builder.WriteByte('\n')
	builder.WriteString("source_fingerprint: ")
	builder.WriteString(strconv.Quote(fingerprint))
	builder.WriteString("\n---\n\n")

	builder.WriteString("# ")
	builder.WriteString(draft.Title)
	builder.WriteString("\n\n## 摘要\n\n")
	builder.WriteString(draft.Summary)
	builder.WriteString("\n\n## 内容\n\n")
	builder.WriteString(draft.Body)
	builder.WriteByte('\n')

	return builder.String()
}

func fingerprint(content string) string {
	return hashString(normalizeText(content))
}

func hashString(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}

func normalizeText(content string) string {
	var builder strings.Builder
	space := true

	for _, r := range strings.ToLower(content) {
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			builder.WriteRune(r)
			space = false
			continue
		}

		if !space {
			builder.WriteByte(' ')
			space = true
		}
	}

	return strings.TrimSpace(builder.String())
}

func tokenize(content string) map[string]struct{} {
	result := make(map[string]struct{})

	for _, token := range strings.Fields(normalizeText(content)) {
		if token == "" {
			continue
		}
		result[token] = struct{}{}
	}

	return result
}

func jaccard(a, b map[string]struct{}) float64 {
	if len(a) == 0 && len(b) == 0 {
		return 1
	}

	intersection := 0

	for word := range a {
		if _, ok := b[word]; ok {
			intersection++
		}
	}

	union := len(a) + len(b) - intersection
	if union == 0 {
		return 0
	}

	return float64(intersection) / float64(union)
}

func atomicWrite(path string, content []byte) error {
	dir := filepath.Dir(path)

	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}

	file, err := os.CreateTemp(dir, ".curation-*.tmp")
	if err != nil {
		return err
	}

	tmp := file.Name()
	defer os.Remove(tmp)

	if _, err := file.Write(content); err != nil {
		file.Close()
		return err
	}

	if err := file.Sync(); err != nil {
		file.Close()
		return err
	}

	if err := file.Close(); err != nil {
		return err
	}

	return os.Rename(tmp, path)
}
