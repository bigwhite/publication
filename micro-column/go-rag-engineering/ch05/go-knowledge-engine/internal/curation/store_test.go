package curation

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeTestFile(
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

func newTestStore(t *testing.T) (*Store, string) {
	t.Helper()

	root := t.TempDir()
	sourceRoot := filepath.Join(t.TempDir(), "sources")

	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}

	if err := os.MkdirAll(sourceRoot, 0o755); err != nil {
		t.Fatal(err)
	}

	store, err := NewStore(root)
	if err != nil {
		t.Fatal(err)
	}

	return store, sourceRoot
}

func TestProposeAndApprove(t *testing.T) {
	store, sourceRoot := newTestStore(t)

	writeTestFile(
		t,
		sourceRoot,
		"engineering/timeout.md",
		`# Timeout Policy

HTTP requests should use explicit timeouts.
Retries must be bounded.
`,
	)

	candidate, err := store.Propose(
		context.Background(),
		sourceRoot,
		"engineering/timeout.md",
		SimpleExtractor{},
	)
	if err != nil {
		t.Fatal(err)
	}

	if candidate.Status != StatusPending {
		t.Fatalf("expected pending, got %s", candidate.Status)
	}

	if candidate.Title != "Timeout Policy" {
		t.Fatalf("unexpected title: %s", candidate.Title)
	}

	if candidate.Fingerprint == "" {
		t.Fatal("expected fingerprint")
	}

	got, err := store.Approve(
		candidate.ID,
		"topics/timeout-policy.md",
		false,
	)
	if err != nil {
		t.Fatal(err)
	}

	if got.Status != StatusApproved {
		t.Fatalf("expected approved, got %s", got.Status)
	}

	target := filepath.Join(
		store.root,
		"topics",
		"timeout-policy.md",
	)

	content, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(string(content), "Timeout Policy") {
		t.Fatal("expected target to contain title")
	}

	logPath := filepath.Join(store.curationDir, "changes.jsonl")
	if _, err := os.Stat(logPath); err != nil {
		t.Fatalf("expected change log: %v", err)
	}
}

func TestReject(t *testing.T) {
	store, sourceRoot := newTestStore(t)

	writeTestFile(
		t,
		sourceRoot,
		"incident.md",
		"# Incident\n\nA connection timeout occurred.\n",
	)

	candidate, err := store.Propose(
		context.Background(),
		sourceRoot,
		"incident.md",
		SimpleExtractor{},
	)
	if err != nil {
		t.Fatal(err)
	}

	got, err := store.Reject(candidate.ID, "not reusable")
	if err != nil {
		t.Fatal(err)
	}

	if got.Status != StatusRejected {
		t.Fatalf("expected rejected, got %s", got.Status)
	}

	if got.Reason != "not reusable" {
		t.Fatalf("unexpected reason: %s", got.Reason)
	}

	if _, err := os.Stat(
		filepath.Join(store.root, "topics", candidate.ID+".md"),
	); !os.IsNotExist(err) {
		t.Fatal("rejected candidate must not be published")
	}
}

func TestDuplicateHint(t *testing.T) {
	store, sourceRoot := newTestStore(t)

	content := `# Timeout Policy

HTTP requests should use explicit timeouts.
Retries must be bounded.
`

	writeTestFile(t, sourceRoot, "timeout.md", content)
	writeTestFile(t, store.root, "engineering/timeout-copy.md", content)

	candidate, err := store.Propose(
		context.Background(),
		sourceRoot,
		"timeout.md",
		SimpleExtractor{},
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(candidate.Similar) == 0 {
		t.Fatal("expected a similar document")
	}

	if !candidate.Similar[0].Exact {
		t.Fatal("expected an exact duplicate hint")
	}
}

func TestApproveRequiresExplicitReplace(t *testing.T) {
	store, sourceRoot := newTestStore(t)

	writeTestFile(t, sourceRoot, "new.md", "# New Policy\n\nNew content.\n")
	writeTestFile(t, store.root, "topics/existing.md", "# Existing\n\nOld content.\n")

	candidate, err := store.Propose(
		context.Background(),
		sourceRoot,
		"new.md",
		SimpleExtractor{},
	)
	if err != nil {
		t.Fatal(err)
	}

	_, err = store.Approve(candidate.ID, "topics/existing.md", false)
	if err == nil {
		t.Fatal("expected overwrite to be rejected")
	}

	got, err := store.Approve(candidate.ID, "topics/existing.md", true)
	if err != nil {
		t.Fatal(err)
	}

	if got.Status != StatusApproved {
		t.Fatalf("expected approved, got %s", got.Status)
	}

	history, err := os.ReadDir(filepath.Join(store.curationDir, "history"))
	if err != nil {
		t.Fatal(err)
	}

	if len(history) != 1 {
		t.Fatalf("expected one backup, got %d", len(history))
	}
}

func TestTargetPathTraversalRejected(t *testing.T) {
	store, sourceRoot := newTestStore(t)

	writeTestFile(t, sourceRoot, "new.md", "# New\n\nContent.\n")

	candidate, err := store.Propose(
		context.Background(),
		sourceRoot,
		"new.md",
		SimpleExtractor{},
	)
	if err != nil {
		t.Fatal(err)
	}

	_, err = store.Approve(candidate.ID, "../outside.md", false)
	if err == nil {
		t.Fatal("expected path traversal to be rejected")
	}
}

func TestList(t *testing.T) {
	store, sourceRoot := newTestStore(t)

	writeTestFile(t, sourceRoot, "a.md", "# A\n\nContent A.\n")
	writeTestFile(t, sourceRoot, "b.md", "# B\n\nContent B.\n")

	for _, source := range []string{"a.md", "b.md"} {
		if _, err := store.Propose(
			context.Background(),
			sourceRoot,
			source,
			SimpleExtractor{},
		); err != nil {
			t.Fatal(err)
		}
	}

	candidates, err := store.List()
	if err != nil {
		t.Fatal(err)
	}

	if len(candidates) != 2 {
		t.Fatalf("expected 2 candidates, got %d", len(candidates))
	}
}
