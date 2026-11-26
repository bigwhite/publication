package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"example.com/go-knowledge-engine/internal/curation"
)

func main() {
	root := flag.String(
		"root",
		"./knowledge",
		"knowledge root directory",
	)

	sources := flag.String(
		"sources",
		"./sources",
		"source root directory",
	)

	action := flag.String(
		"action",
		"list",
		"action: propose, list, approve, reject",
	)

	source := flag.String(
		"source",
		"",
		"source file relative to sources root",
	)

	id := flag.String(
		"id",
		"",
		"candidate id",
	)

	target := flag.String(
		"target",
		"",
		"target markdown path relative to knowledge root",
	)

	replace := flag.Bool(
		"replace",
		false,
		"explicitly replace an existing target file",
	)

	reason := flag.String(
		"reason",
		"",
		"reason for rejecting a candidate",
	)

	flag.Parse()

	store, err := curation.NewStore(*root)
	if err != nil {
		fatal(err)
	}

	var result any

	switch *action {
	case "propose":
		if *source == "" {
			fatal(fmt.Errorf("-source is required"))
		}

		candidate, err := store.Propose(
			context.Background(),
			*sources,
			*source,
			curation.SimpleExtractor{},
		)
		if err != nil {
			fatal(err)
		}

		result = candidate

	case "list":
		candidates, err := store.List()
		if err != nil {
			fatal(err)
		}
		result = candidates

	case "approve":
		if *id == "" {
			fatal(fmt.Errorf("-id is required"))
		}

		candidate, err := store.Approve(
			*id,
			*target,
			*replace,
		)
		if err != nil {
			fatal(err)
		}
		result = candidate

	case "reject":
		if *id == "" {
			fatal(fmt.Errorf("-id is required"))
		}

		candidate, err := store.Reject(*id, *reason)
		if err != nil {
			fatal(err)
		}
		result = candidate

	default:
		fatal(fmt.Errorf("unknown action: %s", *action))
	}

	output, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		fatal(err)
	}

	fmt.Println(string(output))
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}
