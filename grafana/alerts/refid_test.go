package alerts

import (
	"encoding/json"
	"testing"

	"github.com/grafana/grafana-foundation-sdk/go/alertingv0alpha1"

	"jade.fyi/grafana/refid"
)

// See package refid for why.
func TestRefIDsAreNamed(t *testing.T) {
	for _, rule := range rules(t) {
		for ref := range rule.spec.Expressions {
			if err := refid.Check(ref); err != nil {
				t.Errorf("%s: %v", rule.title, err)
			}
		}
	}
}

// What the rule engine actually joins on: an expression's model names itself,
// and a threshold or math expression names its input. A slip in either
// evaluates the wrong thing or nothing.
func TestRefIDsAgree(t *testing.T) {
	for _, rule := range rules(t) {
		for ref, e := range rule.spec.Expressions {
			var model struct {
				RefID      string `json:"refId"`
				Type       string `json:"type"`
				Expression string `json:"expression"`
			}
			body, err := json.Marshal(e.Model)
			if err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(body, &model); err != nil {
				t.Fatal(err)
			}
			if model.RefID != ref {
				t.Errorf("%s: expression %q has a model with refId %q", rule.title, ref, model.RefID)
			}
			// Math expressions name theirs inside $… and are not checked here.
			if model.Type == "threshold" || model.Type == "reduce" {
				if _, ok := rule.spec.Expressions[model.Expression]; !ok {
					t.Errorf("%s: %s expression %q reads %q, which the rule doesn't have",
						rule.title, model.Type, ref, model.Expression)
				}
			}
		}
	}
}

type builtRule struct {
	title string
	spec  alertingv0alpha1.AlertRuleSpec
}

func rules(t *testing.T) []builtRule {
	t.Helper()
	var out []builtRule
	for _, builder := range All() {
		m, err := builder.Build()
		if err != nil {
			t.Fatal(err)
		}
		spec, ok := m.Spec.(alertingv0alpha1.AlertRuleSpec)
		if !ok {
			t.Fatalf("%s: spec is a %T, not an alert rule", m.Metadata.Name, m.Spec)
		}
		out = append(out, builtRule{title: spec.Title, spec: spec})
	}
	return out
}
