package dashboards

import (
	"github.com/grafana/grafana-foundation-sdk/go/cog"
	"github.com/grafana/grafana-foundation-sdk/go/cog/variants"
	"github.com/grafana/grafana-foundation-sdk/go/common"
	"github.com/grafana/grafana-foundation-sdk/go/dashboard"
	"github.com/grafana/grafana-foundation-sdk/go/prometheus"
)

// prom is the stack's own Prometheus, which every query here reads.
var prom = common.DataSourceRef{
	Type: new("prometheus"),
	Uid:  new("grafanacloud-prom"),
}

type prometheusQuery = prometheus.DataqueryBuilder

// query is a Prometheus range query, which is what nearly every panel draws.
func query(expr string) *prometheusQuery {
	return prometheus.NewDataqueryBuilder().Datasource(prom).Expr(expr).Range()
}

// targets names a panel's queries A, B, C... in order, except any that were
// given a refId of their own.
func targets(queries ...*prometheusQuery) []cog.Builder[variants.Dataquery] {
	out := make([]cog.Builder[variants.Dataquery], len(queries))
	for i, q := range queries {
		if built, err := q.Build(); err == nil && built.(prometheus.Dataquery).RefId == nil {
			q = q.RefId(string(rune('A' + i)))
		}
		out[i] = q
	}
	return out
}

// at is a panel's place on the 24-column grid.
func at(x, y, w, h uint32) dashboard.GridPos {
	return dashboard.GridPos{X: x, Y: y, W: w, H: h}
}

// thresholds is an absolute threshold scale: the colour from each value up.
func thresholds(steps ...dashboard.Threshold) *dashboard.ThresholdsConfigBuilder {
	return dashboard.NewThresholdsConfigBuilder().Mode(dashboard.ThresholdsModeAbsolute).Steps(steps)
}

func step(value float64, color string) dashboard.Threshold {
	return dashboard.Threshold{Value: new(value), Color: color}
}

// Grafana's default threshold scale for a new panel.
var defaultThresholds = thresholds(step(0, "green"), step(80, "red"))

// The old Singlestat-era green/amber/red, from `amber` and `red` up.
func trafficLight(amber, red float64) *dashboard.ThresholdsConfigBuilder {
	return thresholds(
		step(0, "rgba(50, 172, 45, 0.97)"),
		step(amber, "rgba(237, 129, 40, 0.89)"),
		step(red, "rgba(245, 54, 54, 0.9)"),
	)
}

// nullAsNA shows "N/A" when a single-value panel's query returns nothing.
var nullAsNA = []dashboard.ValueMapping{{
	SpecialValueMap: &dashboard.SpecialValueMap{
		Type: dashboard.MappingTypeSpecialValue,
		Options: dashboard.DashboardSpecialValueMapOptions{
			Match:  dashboard.SpecialValueMatchNull,
			Result: dashboard.ValueMappingResult{Text: new("N/A")},
		},
	},
}}

// lastValue reduces a series to its latest non-null value, for panels that
// show one number.
func lastValue() *common.ReduceDataOptionsBuilder {
	return common.NewReduceDataOptionsBuilder().Values(false).Calcs([]string{"lastNotNull"})
}

func colorBy(mode dashboard.FieldColorModeId) *dashboard.FieldColorBuilder {
	return dashboard.NewFieldColorBuilder().Mode(mode)
}

// section is a row and the panels under it. Grafana stores the two
// differently depending on whether the row is collapsed: a collapsed row
// holds its panels, an expanded one is followed by them. Building rows only
// through here keeps those two from getting mixed up.
type section struct {
	row       *dashboard.RowBuilder
	collapsed bool
	panels    []cog.Builder[dashboard.Panel]
}

// row is a full-width row header at height y.
func row(id uint32, title string, y uint32) *dashboard.RowBuilder {
	return dashboard.NewRowBuilder(title).Id(id).GridPos(at(0, y, 24, 1))
}

func expanded(row *dashboard.RowBuilder, panels ...cog.Builder[dashboard.Panel]) section {
	return section{row: row, panels: panels}
}

func collapsed(row *dashboard.RowBuilder, panels ...cog.Builder[dashboard.Panel]) section {
	return section{row: row, collapsed: true, panels: panels}
}

func withSections(d *dashboard.DashboardBuilder, sections ...section) *dashboard.DashboardBuilder {
	for _, s := range sections {
		if !s.collapsed {
			d = d.WithRow(s.row.Collapsed(false))
			for _, p := range s.panels {
				d = d.WithPanel(p)
			}
			continue
		}
		r := s.row.Collapsed(true)
		for _, p := range s.panels {
			r = r.WithPanel(p)
		}
		d = d.WithRow(r)
	}
	return d
}

// baseStep is a threshold scale's first step, which applies from minus
// infinity: Grafana writes it with a null value.
func baseStep(color string) dashboard.Threshold {
	return dashboard.Threshold{Color: color}
}

// onlyFields keeps the fields (series) whose names match a regex.
func onlyFields(pattern string) dashboard.DataTransformerConfig {
	return dashboard.DataTransformerConfig{
		Id:      "filterFieldsByName",
		Options: map[string]any{"include": map[string]any{"pattern": pattern}},
	}
}

// renameFields renames fields matching a regex, with $1... for its groups.
func renameFields(regex, to string) dashboard.DataTransformerConfig {
	return dashboard.DataTransformerConfig{
		Id:      "renameByRegex",
		Options: map[string]any{"regex": regex, "renamePattern": to},
	}
}
