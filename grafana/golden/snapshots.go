package golden

import (
	"encoding/json"
	"io/fs"
	"path"
	"strings"
	"testing"
)

// CheckSnapshots tests every built manifest against its snapshot in
// snapshots, kept normalized at <Kind>/<name>.json, and that every snapshot
// there belongs to one of them.
func CheckSnapshots(t *testing.T, snapshots fs.FS, built []any) {
	t.Helper()
	checked := map[string]bool{}
	for _, manifest := range built {
		got := Normalize(roundTrip(t, manifest))
		meta, _ := got["metadata"].(map[string]any)
		file := path.Join(got["kind"].(string), meta["name"].(string)+".json")
		checked[file] = true
		t.Run(file, func(t *testing.T) {
			want := read(t, snapshots, file)
			if d := Diff(want, got); len(d) > 0 {
				t.Errorf("%d differences from the snapshot (want is the snapshot):\n  %s", len(d), strings.Join(d, "\n  "))
			}
		})
	}

	// A snapshot with no resource is one deleted without its snapshot, or
	// renamed: either way the loop above would never look at it.
	err := fs.WalkDir(snapshots, ".", func(file string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && !checked[file] {
			t.Errorf("%s: snapshot of a resource that isn't built", file)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, snapshots fs.FS, file string) Manifest {
	t.Helper()
	body, err := fs.ReadFile(snapshots, file)
	if err != nil {
		t.Fatalf("no snapshot: %v", err)
	}
	var m Manifest
	if err := json.Unmarshal(body, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

// roundTrip turns a built manifest into the generic JSON form a snapshot is
// decoded into, through the same encoding generate writes.
func roundTrip(t *testing.T, manifest any) Manifest {
	t.Helper()
	body, err := json.Marshal(manifest)
	if err != nil {
		t.Fatal(err)
	}
	var m Manifest
	if err := json.Unmarshal(body, &m); err != nil {
		t.Fatal(err)
	}
	return m
}
