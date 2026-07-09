// Command generate writes every managed Grafana resource as a manifest, at
// OUT_DIR/<Kind>/<name>.json, the layout `gcx resources push -p` reads.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"jade.fyi/grafana/dashboards"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: generate OUT_DIR")
		os.Exit(2)
	}
	if err := generate(os.Args[1]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func generate(outDir string) error {
	// Two resources with one kind and name would silently overwrite each
	// other's file, and gcx would push whichever was written last.
	seen := map[string]bool{}
	for _, builder := range dashboards.All() {
		manifest, err := builder.Build()
		if err != nil {
			return fmt.Errorf("building manifest: %w", err)
		}
		rel := filepath.Join(manifest.Kind, manifest.Metadata.Name+".json")
		if seen[rel] {
			return fmt.Errorf("two resources are both %s", rel)
		}
		seen[rel] = true

		body, err := json.MarshalIndent(manifest, "", "  ")
		if err != nil {
			return fmt.Errorf("%s: marshalling: %w", rel, err)
		}
		path := filepath.Join(outDir, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(path, append(body, '\n'), 0o644); err != nil {
			return err
		}
	}
	return nil
}
