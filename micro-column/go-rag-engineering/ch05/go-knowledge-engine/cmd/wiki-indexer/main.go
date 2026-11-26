package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"example.com/go-knowledge-engine/internal/wiki"
)

type report struct {
	Documents       int         `json:"documents"`
	Links           int         `json:"links"`
	ResolvedLinks   int         `json:"resolved_links"`
	UnresolvedLinks int         `json:"unresolved_links"`
	AmbiguousLinks  int         `json:"ambiguous_links"`
	Orphans         []string    `json:"orphans"`
	BrokenLinks     []wiki.Link `json:"broken_links"`
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run() error {
	root := flag.String(
		"root",
		"./knowledge",
		"knowledge directory",
	)

	action := flag.String(
		"action",
		"report",
		"report, links, backlinks, orphans, broken, related",
	)

	path := flag.String(
		"path",
		"",
		"document path for backlinks or related action",
	)

	flag.Parse()

	idx, err := wiki.Build(*root)
	if err != nil {
		return err
	}

	var output any

	switch *action {
	case "report":
		output = buildReport(idx)

	case "links":
		output = idx.Links

	case "backlinks":
		if *path == "" {
			return fmt.Errorf("backlinks requires -path")
		}

		if !idx.DocumentExists(*path) {
			return fmt.Errorf("document not found: %s", *path)
		}

		output = idx.BacklinksOf(*path)

	case "orphans":
		var paths []string

		for _, doc := range idx.Orphans() {
			paths = append(paths, doc.Path)
		}

		output = paths

	case "broken":
		output = idx.BrokenLinks()

	case "related":
		if *path == "" {
			return fmt.Errorf("related requires -path")
		}

		if !idx.DocumentExists(*path) {
			return fmt.Errorf("document not found: %s", *path)
		}

		output = idx.Related(*path)

	default:
		return fmt.Errorf("unknown action: %s", *action)
	}

	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")

	return encoder.Encode(output)
}

func buildReport(idx *wiki.Index) report {
	result := report{
		Documents:   len(idx.Documents),
		Links:       len(idx.Links),
		Orphans:     make([]string, 0),
		BrokenLinks: idx.BrokenLinks(),
	}

	for _, link := range idx.Links {
		switch link.Status {
		case wiki.LinkResolved:
			result.ResolvedLinks++

		case wiki.LinkUnresolved:
			result.UnresolvedLinks++

		case wiki.LinkAmbiguous:
			result.AmbiguousLinks++
		}
	}

	for _, doc := range idx.Orphans() {
		result.Orphans = append(result.Orphans, doc.Path)
	}

	return result
}
