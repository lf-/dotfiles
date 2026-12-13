package golden

import (
	"encoding/json"
	"slices"
	"testing"
)

// The risk in a normalizer is hiding a real difference, so most of these are
// things it must keep.
func TestNormalize(t *testing.T) {
	cases := []struct {
		name     string
		spec     string
		wantSpec string
	}{
		{
			"drops UI bookkeeping anywhere",
			`{"panels": [{"type": "stat", "pluginVersion": "13.0.0", "$$hashKey": "object:1"}]}`,
			`{"panels": [{"type": "stat"}]}`,
		},
		{
			"drops query editor state, keeps the query",
			`{"panels": [{"targets": [{"expr": "up", "range": true, "useBackend": false, "step": 240}]}]}`,
			`{"panels": [{"targets": [{"expr": "up", "range": true}]}]}`,
		},
		{
			"a query with no mode is a range query",
			`{"panels": [{"targets": [{"expr": "a"}, {"expr": "b", "instant": false}, {"expr": "c", "instant": true}, {"expr": "d", "range": false, "instant": true}]}]}`,
			`{"panels": [{"targets": [{"expr": "a", "range": true}, {"expr": "b", "range": true}, {"expr": "c", "instant": true}, {"expr": "d", "range": false, "instant": true}]}]}`,
		},
		{
			"drops query defaults only at their default",
			`{"panels": [{"targets": [
				{"range": true, "format": "time_series", "intervalFactor": 1, "exemplar": false},
				{"range": true, "format": "table", "intervalFactor": 2, "exemplar": true}
			]}]}`,
			`{"panels": [{"targets": [
				{"range": true},
				{"range": true, "format": "table", "intervalFactor": 2, "exemplar": true}
			]}]}`,
		},
		{
			"keeps `step` outside a query",
			`{"panels": [{"options": {"step": 240}}]}`,
			`{"panels": [{"options": {"step": 240}}]}`,
		},
		{
			"drops gauge styling only on gauges",
			`{"panels": [
				{"type": "gauge", "options": {"shape": "gauge", "showThresholdLabels": false}},
				{"type": "stat", "options": {"shape": "gauge"}}
			]}`,
			`{"panels": [
				{"type": "gauge", "options": {"showThresholdLabels": false}},
				{"type": "stat", "options": {"shape": "gauge"}}
			]}`,
		},
		{
			"knows a gauge nested in a collapsed row",
			`{"panels": [{"type": "row", "panels": [{"type": "gauge", "options": {"sparkline": false}}]}]}`,
			`{"panels": [{"type": "row", "panels": [{"type": "gauge", "options": {}}]}]}`,
		},
		{
			"drops defaults only at their default",
			`{"panels": [
				{"transparent": false, "overrides": [], "panels": []},
				{"transparent": true, "overrides": [{"matcher": {}}], "panels": [{}]}
			]}`,
			`{"panels": [
				{},
				{"transparent": true, "overrides": [{"matcher": {}}], "panels": [{}]}
			]}`,
		},
		{
			"empty strings and lists are unset; false, zero and {} are values",
			`{"panels": [{"interval": "", "calcs": [], "show": false, "decimals": 0, "text": {}}]}`,
			`{"panels": [{"show": false, "decimals": 0, "text": {}}]}`,
		},
		{
			"drops interval settings only off non-interval variables",
			`{"templating": {"list": [
				{"type": "query", "auto": false, "auto_count": 30, "auto_min": "10s"},
				{"type": "interval", "auto": true, "auto_count": 30, "auto_min": "10s"}
			]}}`,
			`{"templating": {"list": [
				{"type": "query"},
				{"type": "interval", "auto": true, "auto_count": 30, "auto_min": "10s"}
			]}}`,
		},
		{
			"drops variable defaults only at their default",
			`{"templating": {"list": [
				{"regexApplyTo": "value", "valuesFormat": "csv", "current": {"text": "", "value": ""}},
				{"regexApplyTo": "text", "valuesFormat": "json", "current": {"text": "cube"}}
			]}}`,
			`{"templating": {"list": [
				{},
				{"regexApplyTo": "text", "valuesFormat": "json", "current": {"text": "cube"}}
			]}}`,
		},
		{
			"drops placement only of a hidden annotation",
			`{"annotations": {"list": [{"hide": true, "placement": "inControlsMenu"}, {"hide": false, "placement": "inControlsMenu"}]}}`,
			`{"annotations": {"list": [{"hide": true}, {"hide": false, "placement": "inControlsMenu"}]}}`,
		},
		{
			"a table without a footer is one either way; a footer that shows is kept",
			`{"panels": [
				{"type": "table", "options": {"footer": {"show": false, "countRows": false}, "frameIndex": 0, "showTypeIcons": false}, "fieldConfig": {"defaults": {"custom": {"footer": {"reducers": []}}}}},
				{"type": "table", "options": {"footer": {"show": true}, "frameIndex": 1}}
			]}`,
			`{"panels": [
				{"type": "table", "options": {}, "fieldConfig": {"defaults": {"custom": {}}}},
				{"type": "table", "options": {"footer": {"show": true}, "frameIndex": 1}}
			]}`,
		},
		{
			"keeps repeatDirection on a repeating panel",
			`{"panels": [{"repeat": "node", "repeatDirection": "h"}, {"repeatDirection": "h"}]}`,
			`{"panels": [{"repeat": "node", "repeatDirection": "h"}, {}]}`,
		},
		{
			"drops query editor state from an alert rule's query",
			`{"expressions": {"A": {"model": {"expr": "up", "editorMode": "builder", "exemplar": false}}}}`,
			`{"expressions": {"A": {"model": {"expr": "up"}}}}`,
		},
		{
			"drops the annotations the server mirrors panelRef into, only while they agree with it",
			`{"panelRef": {"dashboardUID": "d", "panelID": 3}, "annotations": {"__dashboardUid__": "d", "__panelId__": "3", "summary": "s"}}`,
			`{"panelRef": {"dashboardUID": "d", "panelID": 3}, "annotations": {"summary": "s"}}`,
		},
		{
			"keeps panel annotations that disagree with panelRef",
			`{"panelRef": {"dashboardUID": "d", "panelID": 3}, "annotations": {"__dashboardUid__": "e", "__panelId__": "4"}}`,
			`{"panelRef": {"dashboardUID": "d", "panelID": 3}, "annotations": {"__dashboardUid__": "e", "__panelId__": "4"}}`,
		},
		{
			"drops what a threshold doesn't read from its conditions, and only from a threshold's",
			`{"expressions": {
				"C": {"model": {"type": "threshold", "conditions": [{"evaluator": {"params": [0], "type": "ne"}, "operator": {"type": "and"}, "query": {"params": ["A"]}, "reducer": {"type": "last"}, "type": "query"}]}},
				"D": {"model": {"type": "classic_conditions", "conditions": [{"evaluator": {"params": [0], "type": "ne"}, "operator": {"type": "and"}, "query": {"params": ["A"]}, "reducer": {"type": "last"}, "type": "query"}]}}
			}}`,
			`{"expressions": {
				"C": {"model": {"type": "threshold", "conditions": [{"evaluator": {"params": [0], "type": "ne"}}]}},
				"D": {"model": {"type": "classic_conditions", "conditions": [{"evaluator": {"params": [0], "type": "ne"}, "operator": {"type": "and"}, "query": {"params": ["A"]}, "reducer": {"type": "last"}, "type": "query"}]}}
			}}`,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := Normalize(Manifest{"spec": decode(t, c.spec)})["spec"]
			if d := Diff(decode(t, c.wantSpec), got); len(d) > 0 {
				t.Errorf("normalized spec differs:\n%s", lines(d))
			}
		})
	}
}

func TestNormalizeKeepsOnlyIdentityAndSpec(t *testing.T) {
	m := decode(t, `{
		"apiVersion": "dashboard.grafana.app/v1", "kind": "Dashboard",
		"metadata": {"name": "cube", "resourceVersion": "1", "annotations": {"grafana.app/folder": ""}},
		"spec": {}, "status": {}
	}`).(map[string]any)
	want := decode(t, `{"apiVersion": "dashboard.grafana.app/v1", "kind": "Dashboard", "metadata": {"name": "cube"}, "spec": {}}`)
	if d := Diff(want, Normalize(m)); len(d) > 0 {
		t.Errorf("differs:\n%s", lines(d))
	}
}

// Where an alert rule lives is part of what it is: moving it to another group
// changes when it's evaluated.
func TestNormalizeKeepsAlertRulePlacement(t *testing.T) {
	m := decode(t, `{
		"apiVersion": "rules.alerting.grafana.app/v1beta1", "kind": "AlertRule",
		"metadata": {
			"name": "r", "namespace": "stacks-1",
			"annotations": {"grafana.app/folder": "f", "grafana.com/updatedBy": "someone"},
			"labels": {"grafana.app/folder": "f", "grafana.com/group": "Alarms", "grafana.com/group-index": "1"}
		},
		"spec": {}
	}`).(map[string]any)
	want := decode(t, `{
		"apiVersion": "rules.alerting.grafana.app/v1beta1", "kind": "AlertRule",
		"metadata": {"name": "r", "annotations": {"grafana.app/folder": "f"}, "labels": {"grafana.com/group": "Alarms", "grafana.com/group-index": "1"}},
		"spec": {}
	}`)
	if d := Diff(want, Normalize(m)); len(d) > 0 {
		t.Errorf("differs:\n%s", lines(d))
	}
}

func TestDiff(t *testing.T) {
	want := decode(t, `{"panels": [{"title": "CPU", "targets": [{"expr": "up", "range": true}]}, {"title": "RAM"}]}`)
	got := decode(t, `{"panels": [{"title": "CPU", "targets": [{"expr": "up", "instant": true}]}]}`)
	wantLines := []string{
		`panels[0].targets[0].instant: want <missing>, got true`,
		`panels[0].targets[0].range: want true, got <missing>`,
		`panels[1]: want {"title":"RAM"}, got <missing>`,
	}
	if d := Diff(want, got); !slices.Equal(d, wantLines) {
		t.Errorf("got:\n%s\nwant:\n%s", lines(d), lines(wantLines))
	}
}

func TestDiffPanelsByID(t *testing.T) {
	want := decode(t, `{"panels": [{"id": 1, "title": "CPU"}, {"id": 2, "title": "RAM", "unit": "bytes"}, {"id": 3, "title": "Disk"}]}`)
	got := decode(t, `{"panels": [{"id": 2, "title": "RAM", "unit": "decbytes"}, {"id": 1, "title": "CPU"}, {"id": 4, "title": "Net"}]}`)
	wantLines := []string{
		`panels: order of ids: want [1,2], got [2,1]`,
		`panels[id=2 "RAM"].unit: want "bytes", got "decbytes"`,
		`panels[id=3 "Disk"]: want {"id":3,"title":"Disk"}, got <missing>`,
		`panels[id=4 "Net"]: want <missing>, got {"id":4,"title":"Net"}`,
	}
	if d := Diff(want, got); !slices.Equal(d, wantLines) {
		t.Errorf("got:\n%s\nwant:\n%s", lines(d), lines(wantLines))
	}
}

func decode(t *testing.T, s string) any {
	t.Helper()
	var v any
	if err := json.Unmarshal([]byte(s), &v); err != nil {
		t.Fatal(err)
	}
	return v
}

func lines(ss []string) string {
	out := ""
	for _, s := range ss {
		out += "  " + s + "\n"
	}
	return out
}
