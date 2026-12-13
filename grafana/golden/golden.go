// Package golden compares Grafana manifests by what they mean rather than by
// their bytes.
//
// A manifest read back from Grafana and one built by the foundation SDK differ
// in ways nobody cares about: server bookkeeping, query-editor UI state,
// defaults one side writes out and the other leaves implicit. Normalize removes
// exactly those, each named in [accepted] with the reason it's safe, so that
// whatever Diff still reports is a difference in the dashboard itself.
package golden

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// Manifest is a decoded JSON manifest, as encoding/json produces into `any`.
type Manifest = map[string]any

// Normalize returns the comparable part of a manifest: its apiVersion, kind,
// name, placement and spec, with every [accepted] difference removed.
func Normalize(m Manifest) Manifest {
	out := Manifest{
		"apiVersion": m["apiVersion"],
		"kind":       m["kind"],
		"spec":       normalize(where{}, m["spec"]),
	}
	if meta, ok := m["metadata"].(map[string]any); ok {
		out["metadata"] = identity(meta)
	}
	return out
}

// identity is the part of a manifest's metadata that says which resource it is
// and where it lives: its name, its folder, and an alert rule's group and place
// in it. The rest is the server's bookkeeping. The server also mirrors the folder into a
// label, which says nothing the annotation doesn't.
func identity(meta map[string]any) map[string]any {
	out := map[string]any{"name": meta["name"]}
	keep := func(field, key string) {
		from, _ := meta[field].(map[string]any)
		if v, _ := from[key].(string); v != "" {
			to, _ := out[field].(map[string]any)
			if to == nil {
				to = map[string]any{}
				out[field] = to
			}
			to[key] = v
		}
	}
	keep("annotations", "grafana.app/folder")
	keep("labels", "grafana.com/group")
	keep("labels", "grafana.com/group-index")
	return out
}

// where is a value's position: the object keys leading to it (array
// elements contribute nothing), the type of the innermost panel holding it,
// and the type of the alert rule expression holding it.
type where struct {
	path      []string
	panelType string
	exprType  string
}

func (w where) under(key string) where {
	w.path = append(slices.Clip(w.path), key)
	return w
}

// in reports whether the innermost enclosing keys are exactly these.
func (w where) in(keys ...string) bool {
	return len(w.path) >= len(keys) && slices.Equal(w.path[len(w.path)-len(keys):], keys)
}

// inExprModel reports whether this is directly in an alert rule expression's
// model, at expressions.<refId>.model.
func (w where) inExprModel() bool {
	n := len(w.path)
	return n >= 3 && w.path[n-3] == "expressions" && w.path[n-1] == "model"
}

// inQuery reports whether this is directly in a datasource query: a panel's
// target, or the model of an alert rule expression.
func (w where) inQuery() bool {
	return w.in("targets") || w.inExprModel()
}

type rule struct {
	why  string
	drop func(w where, obj map[string]any, key string) bool
}

func keys(names ...string) func(string) bool {
	return func(k string) bool { return slices.Contains(names, k) }
}

var (
	uiBookkeeping    = keys("$$hashKey", "pluginVersion")
	thresholdUnread  = keys("operator", "query", "reducer", "type")
	queryEditorState = keys("disableTextWrap", "fullMetaSearch", "includeNullMetadata", "useBackend", "editorMode")
	autoInterval     = keys("auto", "auto_count", "auto_min")
	gaugeStyling     = keys("barShape", "barWidthFactor", "effects", "endpointMarker", "segmentCount", "segmentSpacing", "shape", "sparkline", "textMode")
)

// accepted is every difference the comparison ignores. Anything not covered
// here shows up in Diff, which is the point: add to this list only what is
// noise, and change the resource's code for everything else.
var accepted = []rule{
	{
		why: "written by the Grafana UI for its own bookkeeping",
		drop: func(_ where, _ map[string]any, k string) bool {
			return uiBookkeeping(k)
		},
	},
	{
		why: "state of the query editor's UI, not of the query",
		drop: func(w where, _ map[string]any, k string) bool {
			return w.inQuery() && queryEditorState(k)
		},
	},
	{
		why: "the alert rule editor writes a threshold's conditions in the shape of a classic condition's, and a threshold reads only the evaluators",
		drop: func(w where, _ map[string]any, k string) bool {
			return w.exprType == "threshold" && w.in("model", "conditions") && thresholdUnread(k)
		},
	},
	{
		why: "legacy Prometheus resolution field with no foundation SDK equivalent",
		drop: func(w where, _ map[string]any, k string) bool {
			return w.in("targets") && k == "step"
		},
	},
	{
		why: "the Prometheus datasource's defaults for a query",
		drop: func(w where, obj map[string]any, k string) bool {
			if !w.inQuery() {
				return false
			}
			switch k {
			case "format":
				return obj[k] == "time_series"
			case "instant", "exemplar":
				return obj[k] == false
			case "intervalFactor":
				return obj[k] == 1.0
			}
			return false
		},
	},
	{
		why: "Grafana 13 gauge styling, absent from the foundation SDK; losing it was accepted",
		drop: func(w where, _ map[string]any, k string) bool {
			return w.panelType == "gauge" && w.in("options") && gaugeStyling(k)
		},
	},
	{
		why: "graph-panel option carried over by migration; the time series panel doesn't read it, and the SDK can't write it",
		drop: func(w where, _ map[string]any, k string) bool {
			return w.panelType == "timeseries" && w.in("options") && k == "alertThreshold"
		},
	},
	{
		why: "Grafana 13 time series option the SDK can't write, at its default",
		drop: func(w where, obj map[string]any, k string) bool {
			return w.panelType == "timeseries" && w.in("custom") && k == "showValues" && obj[k] == false
		},
	},
	{
		why: "Grafana reads an empty string or list as unset, and each side writes some of them out",
		drop: func(_ where, obj map[string]any, k string) bool {
			switch v := obj[k].(type) {
			case string:
				return v == ""
			case []any:
				return len(v) == 0
			}
			return false
		},
	},
	{
		why: "a table with no footer, written the pre-Grafana 13 way (the SDK) or the new way (Grafana), and table defaults the SDK writes out",
		drop: func(w where, obj map[string]any, k string) bool {
			if w.panelType != "table" {
				return false
			}
			switch {
			case w.in("options") && k == "footer":
				footer, ok := obj[k].(map[string]any)
				return ok && footer["show"] == false
			case w.in("custom") && k == "footer":
				footer, ok := obj[k].(map[string]any)
				return ok && len(footer) == 0
			case w.in("options") && k == "frameIndex":
				return obj[k] == 0.0
			case w.in("options") && k == "showTypeIcons":
				return obj[k] == false
			}
			return false
		},
	},
	{
		why: "the SDK writes an interval variable's settings onto every variable",
		drop: func(w where, obj map[string]any, k string) bool {
			return w.in("templating", "list") && obj["type"] != "interval" && autoInterval(k)
		},
	},
	{
		why: "variable settings the SDK can't write, at their defaults",
		drop: func(w where, obj map[string]any, k string) bool {
			if !w.in("templating", "list") {
				return false
			}
			switch k {
			case "regexApplyTo":
				return obj[k] == "value"
			case "valuesFormat":
				return obj[k] == "csv"
			case "current":
				// No current value: the first option, once loaded.
				cur, ok := obj[k].(map[string]any)
				return ok && len(cur) == 0
			}
			return false
		},
	},
	{
		why: "where a toggle for a hidden annotation would go, if it were shown",
		drop: func(w where, obj map[string]any, k string) bool {
			return w.in("annotations", "list") && obj["hide"] == true && k == "placement"
		},
	},
	{
		why: "the SDK writes out these defaults, which Grafana leaves implicit",
		drop: func(w where, obj map[string]any, k string) bool {
			switch v := obj[k].(type) {
			case bool:
				return (k == "transparent" || (w.in("timepicker") && k == "hidden")) && !v
			case string:
				// Only means anything alongside `repeat`.
				_, repeats := obj["repeat"]
				return k == "repeatDirection" && !repeats
			}
			return false
		},
	},
}

func normalize(w where, v any) any {
	switch v := v.(type) {
	case map[string]any:
		if t, ok := v["type"].(string); ok && w.in("panels") {
			w.panelType = t
		}
		if t, ok := v["type"].(string); ok && w.inExprModel() {
			w.exprType = t
		}
		if w.in("targets") {
			v = explicitRange(v)
		}
		if len(w.path) == 0 {
			v = withoutPanelMirror(v)
		}
		// Children first, so a rule sees them as they'll compare: an object
		// whose fields are all defaults is then empty.
		children := map[string]any{}
		for k, child := range v {
			children[k] = normalize(w.under(k), child)
		}
		out := map[string]any{}
		for k, child := range children {
			if !dropped(w, children, k) {
				out[k] = child
			}
		}
		return out
	case []any:
		out := make([]any, len(v))
		for i, child := range v {
			out[i] = normalize(w, child)
		}
		return out
	default:
		return v
	}
}

// explicitRange makes a Prometheus query that is neither range nor instant
// say that it's a range query, which is how Grafana runs it: so the code can
// state `.Range()` everywhere without differing from dashboards that left it
// implicit.
func explicitRange(query map[string]any) map[string]any {
	if _, ok := query["range"]; ok || query["instant"] == true {
		return query
	}
	out := maps.Clone(query)
	out["range"] = true
	return out
}

// withoutPanelMirror removes from an alert rule the annotations that the
// server writes from its panelRef, for rules made before panelRef existed, so
// the code can state the link once. While they agree with panelRef they say
// nothing more; once they disagree, that's a difference worth seeing.
func withoutPanelMirror(spec map[string]any) map[string]any {
	ref, _ := spec["panelRef"].(map[string]any)
	annotations, _ := spec["annotations"].(map[string]any)
	if ref == nil || annotations == nil ||
		annotations["__dashboardUid__"] != ref["dashboardUID"] ||
		annotations["__panelId__"] != fmt.Sprint(ref["panelID"]) {
		return spec
	}
	out := maps.Clone(spec)
	out["annotations"] = maps.Clone(annotations)
	delete(out["annotations"].(map[string]any), "__dashboardUid__")
	delete(out["annotations"].(map[string]any), "__panelId__")
	return out
}

func dropped(w where, obj map[string]any, k string) bool {
	return slices.ContainsFunc(accepted, func(r rule) bool { return r.drop(w, obj, k) })
}

// Diff lists every difference between two normalized manifests, one per line
// as `path: want X, got Y`, in path order. Empty means equal.
func Diff(want, got any) []string {
	var out []string
	diff("", want, got, &out)
	return out
}

const missing = "<missing>"

func diff(path string, want, got any, out *[]string) {
	switch w := want.(type) {
	case map[string]any:
		g, ok := got.(map[string]any)
		if !ok {
			break
		}
		names := map[string]bool{}
		for k := range w {
			names[k] = true
		}
		for k := range g {
			names[k] = true
		}
		for _, k := range slices.Sorted(maps.Keys(names)) {
			wv, wok := w[k]
			gv, gok := g[k]
			p := join(path, k)
			switch {
			case !gok:
				*out = append(*out, fmt.Sprintf("%s: want %s, got %s", p, show(wv), missing))
			case !wok:
				*out = append(*out, fmt.Sprintf("%s: want %s, got %s", p, missing, show(gv)))
			default:
				diff(p, wv, gv, out)
			}
		}
		return
	case []any:
		g, ok := got.([]any)
		if !ok {
			break
		}
		if wi, gi := byID(w), byID(g); wi != nil && gi != nil {
			diffByID(path, w, g, wi, gi, out)
			return
		}
		for i := range max(len(w), len(g)) {
			p := fmt.Sprintf("%s[%d]", path, i)
			switch {
			case i >= len(g):
				*out = append(*out, fmt.Sprintf("%s: want %s, got %s", p, show(w[i]), missing))
			case i >= len(w):
				*out = append(*out, fmt.Sprintf("%s: want %s, got %s", p, missing, show(g[i])))
			default:
				diff(p, w[i], g[i], out)
			}
		}
		return
	}
	if !equal(want, got) {
		*out = append(*out, fmt.Sprintf("%s: want %s, got %s", path, show(want), show(got)))
	}
}

// byID indexes a list of panels by id, or returns nil if it isn't one: if
// any element lacks a numeric id, or two share one.
func byID(list []any) map[float64]int {
	index := map[float64]int{}
	for i, e := range list {
		obj, ok := e.(map[string]any)
		if !ok {
			return nil
		}
		id, ok := obj["id"].(float64)
		if _, dup := index[id]; !ok || dup {
			return nil
		}
		index[id] = i
	}
	return index
}

// diffByID compares panels by id rather than by position, so that one missing
// or added panel shows up as that and not as every later panel differing. The
// order still matters (an expanded row owns the panels after it), so a
// difference in it is reported once, as the two id sequences.
func diffByID(path string, want, got []any, wi, gi map[float64]int, out *[]string) {
	ids := func(list []any) []any {
		out := make([]any, len(list))
		for i, e := range list {
			out[i] = e.(map[string]any)["id"]
		}
		return out
	}
	common := func(list []any, other map[float64]int) []any {
		var out []any
		for _, id := range ids(list) {
			if _, ok := other[id.(float64)]; ok {
				out = append(out, id)
			}
		}
		return out
	}
	if wo, gotOrder := common(want, gi), common(got, wi); !equal(wo, gotOrder) {
		*out = append(*out, fmt.Sprintf("%s: order of ids: want %s, got %s", path, show(wo), show(gotOrder)))
	}
	label := func(e any) string {
		obj := e.(map[string]any)
		return fmt.Sprintf("%s[id=%v %q]", path, obj["id"], obj["title"])
	}
	for _, w := range want {
		id := w.(map[string]any)["id"].(float64)
		if i, ok := gi[id]; ok {
			diff(label(w), w, got[i], out)
		} else {
			*out = append(*out, fmt.Sprintf("%s: want %s, got %s", label(w), show(w), missing))
		}
	}
	for _, g := range got {
		if _, ok := wi[g.(map[string]any)["id"].(float64)]; !ok {
			*out = append(*out, fmt.Sprintf("%s: want %s, got %s", label(g), missing, show(g)))
		}
	}
}

func join(path, key string) string {
	if path == "" {
		return key
	}
	return path + "." + key
}

func equal(a, b any) bool {
	ja, _ := json.Marshal(a)
	jb, _ := json.Marshal(b)
	return string(ja) == string(jb)
}

// show renders a value for a diff line, shortened so one wrong panel doesn't
// print a screenful.
func show(v any) string {
	j, err := json.Marshal(v)
	if err != nil {
		return fmt.Sprintf("%v", v)
	}
	s := string(j)
	if len(s) > 120 {
		s = s[:117] + "..."
	}
	return strings.ReplaceAll(s, "\n", " ")
}

// Marshal renders a manifest the way snapshots are stored: indented, with
// sorted keys, so a snapshot's own diff in review is readable.
func Marshal(m Manifest) ([]byte, error) {
	out, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(out, '\n'), nil
}
