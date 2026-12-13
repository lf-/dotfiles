package alerts

import (
	"embed"
	"io/fs"
	"testing"

	"jade.fyi/grafana/golden"
)

// Snapshots of what each rule should be, normalized: see the dashboards'
// TestSnapshots. The zpool rule's started as the live one.
//
//go:embed testdata
var testdata embed.FS

func TestSnapshots(t *testing.T) {
	snapshots, _ := fs.Sub(testdata, "testdata")
	var built []any
	for _, builder := range All() {
		manifest, err := builder.Build()
		if err != nil {
			t.Fatal(err)
		}
		built = append(built, manifest)
	}
	golden.CheckSnapshots(t, snapshots, built)
}
