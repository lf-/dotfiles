// Command normalize reads a Grafana manifest on stdin and writes its
// normalized form (see package golden) to stdout: the form the snapshots in
// dashboards/testdata are kept in.
//
//	gcx resources get dashboards.v1.dashboard.grafana.app/NAME -o json | normalize
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"jade.fyi/grafana/golden"
)

func main() {
	var m golden.Manifest
	if err := json.NewDecoder(os.Stdin).Decode(&m); err != nil {
		fmt.Fprintln(os.Stderr, "normalize: reading manifest:", err)
		os.Exit(1)
	}
	out, err := golden.Marshal(golden.Normalize(m))
	if err != nil {
		fmt.Fprintln(os.Stderr, "normalize:", err)
		os.Exit(1)
	}
	os.Stdout.Write(out)
}
