package dashboards

import (
	"embed"
	"io/fs"
	"testing"

	"jade.fyi/grafana/golden"
)

// Snapshots of what each dashboard should be, normalized. Cube's started as
// the live dashboard, read back from Grafana, which is what made the imported
// code trustworthy; from here on a change to a dashboard updates its snapshot
// in the same commit, so review sees what it does.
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
