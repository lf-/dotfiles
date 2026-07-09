package dashboards

import (
	"embed"
	"encoding/json"
	"path"
	"strings"
	"testing"

	"jade.fyi/grafana/golden"
)

// Snapshots of what each dashboard should be, normalized. Cube's started as
// the live dashboard, read back from Grafana, which is what made the imported
// code trustworthy; from here on a change to a dashboard updates its snapshot
// in the same commit, so review sees what it does.
//
//go:embed testdata
var snapshots embed.FS

func TestSnapshots(t *testing.T) {
	built := map[string]bool{}
	for _, builder := range All() {
		manifest, err := builder.Build()
		if err != nil {
			t.Fatal(err)
		}
		file := path.Join("testdata", manifest.Kind, manifest.Metadata.Name+".json")
		built[file] = true
		t.Run(file, func(t *testing.T) {
			want := read(t, file)
			got := roundTrip(t, manifest)
			if d := golden.Diff(want, golden.Normalize(got)); len(d) > 0 {
				t.Errorf("%d differences from the snapshot (want is the snapshot):\n  %s", len(d), strings.Join(d, "\n  "))
			}
		})
	}

	// A snapshot with no dashboard is one deleted without its snapshot, or
	// renamed: either way the test above would never look at it.
	kinds, _ := snapshots.ReadDir("testdata")
	for _, kind := range kinds {
		files, _ := snapshots.ReadDir(path.Join("testdata", kind.Name()))
		for _, f := range files {
			if file := path.Join("testdata", kind.Name(), f.Name()); !built[file] {
				t.Errorf("%s: snapshot of a resource that All() doesn't build", file)
			}
		}
	}
}

func read(t *testing.T, file string) golden.Manifest {
	t.Helper()
	body, err := snapshots.ReadFile(file)
	if err != nil {
		t.Fatalf("no snapshot: %v", err)
	}
	var m golden.Manifest
	if err := json.Unmarshal(body, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

// roundTrip turns a built manifest into the generic JSON form the snapshot
// was decoded into, through the same encoding generate writes.
func roundTrip(t *testing.T, manifest any) golden.Manifest {
	t.Helper()
	body, err := json.Marshal(manifest)
	if err != nil {
		t.Fatal(err)
	}
	var m golden.Manifest
	if err := json.Unmarshal(body, &m); err != nil {
		t.Fatal(err)
	}
	return m
}
