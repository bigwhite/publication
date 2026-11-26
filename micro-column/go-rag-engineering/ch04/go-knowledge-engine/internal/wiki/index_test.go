package wiki

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func writeFixture(
	t *testing.T,
	root string,
	name string,
	content string,
) {
	t.Helper()

	path := filepath.Join(root, filepath.FromSlash(name))

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func newTestIndex(t *testing.T) *Index {
	t.Helper()

	root := t.TempDir()

	writeFixture(t, root, "INDEX.md", `
# Knowledge Index

[[engineering/timeout]]
`)

	writeFixture(t, root, "engineering/timeout.md", `
---
title: 服务调用超时与重试规范
type: engineering-policy
aliases:
  - timeout policy
  - 服务超时规范
tags:
  - engineering
  - reliability
---

# 服务调用超时与重试规范

历史故障见 [[incidents/order-timeout|订单超时故障]]。

部署要求见 [[operations/deployment#rollback|部署回滚规范]]。

代码示例：

`+"```markdown"+`
[[this-is-not-a-real-link]]
`+"```"+`
`)

	writeFixture(t, root, "incidents/order-timeout.md", `
# 订单服务超时故障复盘

本次故障与 [[timeout policy]] 有关。
`)

	writeFixture(t, root, "operations/deployment.md", `
# 部署与监控规范

部署前检查超时配置。
`)

	writeFixture(t, root, "notes/orphan.md", `
# 临时笔记

这里引用了一份不存在的文档：[[missing-page]]。

下面的代码不应该被识别为链接：

`+"```markdown"+`
[[fake-link]]
`+"```"+`
`)

	idx, err := Build(root)
	if err != nil {
		t.Fatal(err)
	}

	return idx
}

func TestBuildBacklinks(t *testing.T) {
	idx := newTestIndex(t)

	got := idx.BacklinksOf("engineering/timeout.md")

	want := []string{
		"INDEX.md",
		"incidents/order-timeout.md",
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("expected backlinks %v, got %v", want, got)
	}
}

func TestBuildOutgoing(t *testing.T) {
	idx := newTestIndex(t)

	links := idx.OutgoingFrom("engineering/timeout.md")

	if len(links) != 2 {
		t.Fatalf("expected 2 outgoing links, got %d", len(links))
	}

	for _, link := range links {
		if link.Status != LinkResolved {
			t.Fatalf("expected resolved link, got %s", link.Status)
		}
	}
}

func TestBuildAliasResolution(t *testing.T) {
	idx := newTestIndex(t)

	links := idx.OutgoingFrom("incidents/order-timeout.md")

	if len(links) != 1 {
		t.Fatalf("expected 1 outgoing link, got %d", len(links))
	}

	if links[0].Status != LinkResolved {
		t.Fatalf("expected resolved link, got %s", links[0].Status)
	}

	if links[0].ResolvedPath != "engineering/timeout.md" {
		t.Fatalf(
			"expected engineering/timeout.md, got %s",
			links[0].ResolvedPath,
		)
	}
}

func TestBrokenLinks(t *testing.T) {
	idx := newTestIndex(t)

	broken := idx.BrokenLinks()

	if len(broken) != 1 {
		t.Fatalf("expected 1 broken link, got %d", len(broken))
	}

	if broken[0].Target != "missing-page" {
		t.Fatalf("unexpected broken target: %s", broken[0].Target)
	}

	if broken[0].Status != LinkUnresolved {
		t.Fatalf("expected unresolved, got %s", broken[0].Status)
	}
}

func TestOrphans(t *testing.T) {
	idx := newTestIndex(t)

	orphans := idx.Orphans()

	if len(orphans) != 1 {
		t.Fatalf("expected 1 orphan, got %d", len(orphans))
	}

	if orphans[0].Path != "notes/orphan.md" {
		t.Fatalf("unexpected orphan: %s", orphans[0].Path)
	}
}

func TestRelated(t *testing.T) {
	idx := newTestIndex(t)

	got := idx.Related("engineering/timeout.md")

	want := []string{
		"INDEX.md",
		"incidents/order-timeout.md",
		"operations/deployment.md",
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("expected related %v, got %v", want, got)
	}
}

func TestAmbiguousTarget(t *testing.T) {
	root := t.TempDir()

	writeFixture(t, root, "a/guide.md", "# Guide A\n")
	writeFixture(t, root, "b/guide.md", "# Guide B\n")
	writeFixture(t, root, "source.md", "See [[guide]].\n")

	idx, err := Build(root)
	if err != nil {
		t.Fatal(err)
	}

	links := idx.OutgoingFrom("source.md")

	if len(links) != 1 {
		t.Fatalf("expected 1 link, got %d", len(links))
	}

	if links[0].Status != LinkAmbiguous {
		t.Fatalf("expected ambiguous, got %s", links[0].Status)
	}

	if links[0].ResolvedPath != "" {
		t.Fatalf("ambiguous link must not resolve to a path")
	}
}

func TestDocumentExists(t *testing.T) {
	idx := newTestIndex(t)

	if !idx.DocumentExists("engineering/timeout.md") {
		t.Fatal("expected document to exist")
	}

	if idx.DocumentExists("not-found.md") {
		t.Fatal("expected document not to exist")
	}
}
