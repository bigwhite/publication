package fulltext

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestSearchTechnicalIdentifier(t *testing.T) {
	root := t.TempDir()
	dbPath := filepath.Join(t.TempDir(), "fulltext.db")

	writeDoc(t, root, "engineering/timeout.md", `---
title: Go Timeout
tags: [go, timeout]
---

Use context.WithTimeout to set a deadline for downstream RPC calls.
`)

	writeDoc(t, root, "engineering/architecture.md", `---
title: Service Architecture
tags:
  - go
  - architecture
---

The service propagates context values across API boundaries.
`)

	idx, err := Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer idx.Close()

	if err := idx.Rebuild(context.Background(), root); err != nil {
		t.Fatal(err)
	}

	results, err := idx.Search(context.Background(), Options{
		Query: "context.WithTimeout",
		Scope: "all",
		Limit: 10,
	})
	if err != nil {
		t.Fatal(err)
	}

	if len(results) != 1 {
		t.Fatalf("expected 1 result, got %d: %#v", len(results), results)
	}

	if results[0].Path != "engineering/timeout.md" {
		t.Fatalf("unexpected path: %s", results[0].Path)
	}

	if results[0].Title != "Go Timeout" {
		t.Fatalf("unexpected title: %s", results[0].Title)
	}
}

func TestSearchTitleScope(t *testing.T) {
	root := t.TempDir()
	dbPath := filepath.Join(t.TempDir(), "fulltext.db")

	writeDoc(t, root, "a.md", `---
title: Timeout Design
tags: [go]
---

This document explains service deadlines.
`)
	writeDoc(t, root, "b.md", `---
title: Service Architecture
tags: [go]
---

Timeout is important for downstream calls.
`)

	idx, err := Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer idx.Close()

	if err := idx.Rebuild(context.Background(), root); err != nil {
		t.Fatal(err)
	}

	results, err := idx.Search(context.Background(), Options{
		Query: "timeout",
		Scope: "title",
	})
	if err != nil {
		t.Fatal(err)
	}

	if len(results) != 1 {
		t.Fatalf("expected 1 title result, got %d", len(results))
	}

	if results[0].Path != "a.md" {
		t.Fatalf("unexpected title result: %s", results[0].Path)
	}
}

func TestSearchTagsScope(t *testing.T) {
	root := t.TempDir()
	dbPath := filepath.Join(t.TempDir(), "fulltext.db")

	writeDoc(t, root, "security.md", `---
title: Security Guide
tags: [security, go]
---

Review dependencies and security advisories.
`)
	writeDoc(t, root, "timeout.md", `---
title: Timeout Guide
tags: [go, network]
---

Configure request deadlines.
`)

	idx, err := Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer idx.Close()

	if err := idx.Rebuild(context.Background(), root); err != nil {
		t.Fatal(err)
	}

	results, err := idx.Search(context.Background(), Options{
		Query: "security",
		Scope: "tags",
	})
	if err != nil {
		t.Fatal(err)
	}

	if len(results) != 1 || results[0].Path != "security.md" {
		t.Fatalf("unexpected tag results: %#v", results)
	}
}

func TestPhraseSearch(t *testing.T) {
	root := t.TempDir()
	dbPath := filepath.Join(t.TempDir(), "fulltext.db")

	writeDoc(t, root, "a.md", `---
title: Graceful Shutdown
---

A service should support graceful shutdown.
`)
	writeDoc(t, root, "b.md", `---
title: Shutdown
---

The shutdown process can be graceful.
`)

	idx, err := Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer idx.Close()

	if err := idx.Rebuild(context.Background(), root); err != nil {
		t.Fatal(err)
	}

	results, err := idx.Search(context.Background(), Options{
		Query:  "graceful shutdown",
		Phrase: true,
	})
	if err != nil {
		t.Fatal(err)
	}

	if len(results) != 1 || results[0].Path != "a.md" {
		t.Fatalf("unexpected phrase results: %#v", results)
	}
}

func TestRebuildRemovesDeletedDocument(t *testing.T) {
	root := t.TempDir()
	dbPath := filepath.Join(t.TempDir(), "fulltext.db")

	path := writeDoc(t, root, "timeout.md", `---
title: Timeout
---

context.WithTimeout sets a deadline.
`)

	idx, err := Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer idx.Close()

	if err := idx.Rebuild(context.Background(), root); err != nil {
		t.Fatal(err)
	}

	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}

	if err := idx.Rebuild(context.Background(), root); err != nil {
		t.Fatal(err)
	}

	results, err := idx.Search(context.Background(), Options{
		Query: "context.WithTimeout",
	})
	if err != nil {
		t.Fatal(err)
	}

	if len(results) != 0 {
		t.Fatalf("expected no results after rebuild, got %#v", results)
	}
}

func TestInvalidScope(t *testing.T) {
	root := t.TempDir()
	dbPath := filepath.Join(t.TempDir(), "fulltext.db")

	idx, err := Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer idx.Close()

	if err := idx.Rebuild(context.Background(), root); err != nil {
		t.Fatal(err)
	}

	_, err = idx.Search(context.Background(), Options{
		Query: "timeout",
		Scope: "unknown",
	})
	if err == nil {
		t.Fatal("expected unsupported scope error")
	}
}

func writeDoc(t *testing.T, root, name, content string) string {
	t.Helper()

	path := filepath.Join(root, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}
