// Command generate writes every managed Grafana resource as a manifest, at
// OUT_DIR/<Kind>/<name>.json, the layout `gcx resources push -p` reads.
//
// It is also what keeps the preview's directory up to date while `gcx dev
// serve` watches it, so it writes as a watcher would want: nothing until every
// resource has built, each file replaced whole by a rename, and the files of
// resources that are gone removed.
package main

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"jade.fyi/grafana/alerts"
	"jade.fyi/grafana/dashboards"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: generate OUT_DIR")
		os.Exit(2)
	}
	if err := run(os.Args[1]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(outDir string) error {
	files, err := render()
	if err != nil {
		return err
	}
	for rel, body := range files {
		if err := replace(filepath.Join(outDir, rel), body); err != nil {
			return err
		}
	}
	return removeStale(outDir, files)
}

// render builds every resource, keyed by the path it's written at.
func render() (map[string][]byte, error) {
	files := map[string][]byte{}
	for _, builder := range slices.Concat(dashboards.All(), alerts.All()) {
		manifest, err := builder.Build()
		if err != nil {
			return nil, fmt.Errorf("building manifest: %w", err)
		}
		rel := filepath.Join(manifest.Kind, manifest.Metadata.Name+".json")
		// Two resources with one kind and name would get one file, and gcx
		// would push whichever was written last.
		if _, dup := files[rel]; dup {
			return nil, fmt.Errorf("two resources are both %s", rel)
		}
		body, err := json.MarshalIndent(manifest, "", "  ")
		if err != nil {
			return nil, fmt.Errorf("%s: marshalling: %w", rel, err)
		}
		files[rel] = append(body, '\n')
	}
	return files, nil
}

func replace(path string, body []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".generate-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(body); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmp.Name(), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

func removeStale(outDir string, keep map[string][]byte) error {
	return filepath.WalkDir(outDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".json") {
			return err
		}
		rel, err := filepath.Rel(outDir, path)
		if err != nil {
			return err
		}
		if _, ok := keep[rel]; !ok {
			return os.Remove(path)
		}
		return nil
	})
}
