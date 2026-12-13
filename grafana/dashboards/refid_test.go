package dashboards

import (
	"encoding/json"
	"testing"

	"jade.fyi/grafana/refid"
)

// Every query of every panel, rows' included, is named by package refid's
// rule, and uniquely within its panel: Grafana keys a panel's results by ref
// id, so two queries sharing one lose one.
func TestRefIDs(t *testing.T) {
	for _, builder := range All() {
		manifest, err := builder.Build()
		if err != nil {
			t.Fatal(err)
		}
		body, err := json.Marshal(manifest.Spec)
		if err != nil {
			t.Fatal(err)
		}
		var spec struct {
			Panels []panel `json:"panels"`
		}
		if err := json.Unmarshal(body, &spec); err != nil {
			t.Fatal(err)
		}
		checkPanels(t, manifest.Metadata.Name, spec.Panels)
	}
}

type panel struct {
	ID      int     `json:"id"`
	Title   string  `json:"title"`
	Panels  []panel `json:"panels"` // a collapsed row's
	Targets []struct {
		RefID string `json:"refId"`
	} `json:"targets"`
}

func checkPanels(t *testing.T, dashboard string, panels []panel) {
	t.Helper()
	for _, p := range panels {
		seen := map[string]bool{}
		for _, target := range p.Targets {
			if err := refid.Check(target.RefID); err != nil {
				t.Errorf("%s: panel %d %q: %v", dashboard, p.ID, p.Title, err)
			}
			if seen[target.RefID] {
				t.Errorf("%s: panel %d %q: two queries are both %q", dashboard, p.ID, p.Title, target.RefID)
			}
			seen[target.RefID] = true
		}
		checkPanels(t, dashboard, p.Panels)
	}
}
