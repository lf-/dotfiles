package alerts

import (
	"strconv"

	"github.com/grafana/grafana-foundation-sdk/go/alertingv0alpha1"
	"github.com/grafana/grafana-foundation-sdk/go/cog"
	"github.com/grafana/grafana-foundation-sdk/go/common"
	"github.com/grafana/grafana-foundation-sdk/go/expr"
	"github.com/grafana/grafana-foundation-sdk/go/prometheus"
	"github.com/grafana/grafana-foundation-sdk/go/resource"
)

// placement is where a rule lives: a folder, by uid, and maybe a rule group in
// it.
type placement struct {
	folder string
	// group is nil for a rule in no group, which is how the alert rules API
	// creates every rule: it refuses a new rule with a group, and won't move
	// a rule into one. A rule in no group is evaluated on its own trigger.
	group *ruleGroup
}

// ruleGroup is a rule group and the rule's place in its order. The API takes
// both or neither.
type ruleGroup struct {
	name  string
	index int
}

const alarmsFolder = "cffo56qo749hca"

var (
	// alarms is where the rules made by hand began: in the UI, which put them
	// in a group. They stay there.
	alarms = placement{folder: alarmsFolder, group: &ruleGroup{name: "Alarms", index: 1}}
	// inAlarmsFolder is where every rule made here goes.
	inAlarmsFolder = placement{folder: alarmsFolder}
)

const promUID = "grafanacloud-prom"

// manifest wraps a rule for the alert rules API under the name (uid) it lives
// at in Grafana, in its place.
func manifest(name string, at placement, rule *alertingv0alpha1.AlertRuleBuilder) *resource.ManifestBuilder {
	meta := resource.NewMetadataBuilder().
		Name(name).
		Annotations(map[string]string{"grafana.app/folder": at.folder})
	if g := at.group; g != nil {
		meta = meta.Labels(map[string]string{
			"grafana.com/group":       g.name,
			"grafana.com/group-index": strconv.Itoa(g.index),
		})
	}
	m := resource.NewManifestBuilder().
		ApiVersion("rules.alerting.grafana.app/v1beta1").
		Kind("AlertRule").
		Metadata(meta)
	spec, err := rule.Build()
	if err != nil {
		return m.RecordError("spec", err)
	}
	return m.Spec(spec)
}

// toJade sends a rule's notifications straight to jade.
func toJade() alertingv0alpha1.NotificationSettings {
	return alertingv0alpha1.NotificationSettings{
		SimplifiedRouting: &alertingv0alpha1.SimplifiedRouting{
			Type:     alertingv0alpha1.NotificationSettingsTypeSimplifiedRouting,
			Receiver: "jade",
		},
	}
}

// instant is a Prometheus instant query over the stack's own Prometheus, one
// series per row, as the alert rule editor writes them.
//
// A rule's ref ids show up wherever it's read, as the ref_id label of its
// no-data and error alerts and in $values, so name them for what they hold
// rather than leave the editor's A, B, C.
func instant(refID, promql, legend string) alertingv0alpha1.Expression {
	model, err := prometheus.NewDataqueryBuilder().
		Datasource(common.DataSourceRef{Type: new("prometheus"), Uid: new(promUID)}).
		Expr(promql).
		Instant().
		Format(prometheus.PromQueryFormatTable).
		LegendFormat(legend).
		IntervalMs(60000).
		MaxDataPoints(43200).
		RefId(refID).
		Build()
	return alertingv0alpha1.Expression{
		DatasourceUID: new(alertingv0alpha1.DatasourceUID(promUID)),
		// An instant query reads only the end of this; it's what the editor
		// writes.
		RelativeTimeRange: &alertingv0alpha1.RelativeTimeRange{From: "24h0m0s", To: "0s"},
		Model:             must(model, err),
	}
}

// threshold is the rule's condition: true for each series of input that the
// evaluator holds for.
func threshold(refID, input string, evaluator expr.ExprTypeThresholdConditionsEvaluatorType, param float64) alertingv0alpha1.Expression {
	model, err := expr.NewTypeThresholdBuilder().
		Datasource(common.DataSourceRef{Type: new("__expr__"), Uid: new("__expr__")}).
		Expression(input).
		Conditions([]cog.Builder[expr.ExprTypeThresholdConditions]{
			expr.NewExprTypeThresholdConditionsBuilder().
				Evaluator(expr.NewExprTypeThresholdConditionsEvaluatorBuilder().
					Type(evaluator).
					Params([]float64{param})),
		}).
		IntervalMs(1000).
		MaxDataPoints(43200).
		RefId(refID).
		Build()
	return alertingv0alpha1.Expression{
		Model:  must(model, err),
		Source: new(true),
	}
}

// must is for models built from constants: an error there is a mistake in
// this package, which the snapshot test will show.
func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}
