package alerts

import (
	"github.com/grafana/grafana-foundation-sdk/go/alertingv0alpha1"
	"github.com/grafana/grafana-foundation-sdk/go/expr"
	"github.com/grafana/grafana-foundation-sdk/go/resource"
)

// nodeJob is cube's node exporter, built into Alloy, whose systemd collector
// reports each service's state (configs/nix/machines/cube/config.alloy).
const nodeJob = `job="integrations/node_exporter"`

// UnitFailed fires for each systemd service on cube left failed. A failed unit
// stays failed until it's restarted or reset, so this also catches a oneshot
// that failed hours before it was evaluated.
func UnitFailed() *resource.ManifestBuilder {
	return manifest("cube-unit-failed", inAlarmsFolder, alertingv0alpha1.NewAlertRuleBuilder().
		Title("systemd unit failed").
		Trigger(alertingv0alpha1.NewIntervalTriggerBuilder().Interval("1h")).
		For("0s").
		Annotations(map[string]alertingv0alpha1.TemplateString{
			"summary": "{{ $labels.name }} has failed on cube",
			"description": "See `systemctl status {{ $labels.name }}` and `journalctl -u {{ $labels.name }}` on cube. " +
				"It stays failed until restarted, or until `systemctl reset-failed {{ $labels.name }}` if it isn't wanted.",
		}).
		Expressions(alertingv0alpha1.ExpressionMap{
			"failed_state": instant("failed_state",
				`max by (name) (node_systemd_unit_state{`+nodeJob+`, state="failed"})`, "{{name}}"),
			"failed": threshold("failed", "failed_state", expr.ExprTypeThresholdConditionsEvaluatorTypeGt, 0),
		}).
		// No series at all is UnitStatesNotReporting's to report.
		NoDataState(alertingv0alpha1.NoDataStateOk).
		ExecErrState(alertingv0alpha1.ExecErrStateError).
		NotificationSettings(toJade()))
}

// UnitStatesNotReporting fires when cube reports no systemd unit states at
// all, during which UnitFailed can't fire.
func UnitStatesNotReporting() *resource.ManifestBuilder {
	return manifest("cube-unit-states-not-reporting", inAlarmsFolder, alertingv0alpha1.NewAlertRuleBuilder().
		Title("systemd unit states not reporting").
		Trigger(alertingv0alpha1.NewIntervalTriggerBuilder().Interval("1h")).
		For("1h0m0s").
		Annotations(map[string]alertingv0alpha1.TemplateString{
			"summary": "cube isn't reporting the state of its systemd units",
			"description": "Either cube is down, Alloy isn't running, or its systemd collector can't reach systemd. " +
				"Until it's back, a failed unit on cube won't alert.",
		}).
		Expressions(alertingv0alpha1.ExpressionMap{
			"unit_states_missing": instant("unit_states_missing",
				`absent(node_systemd_unit_state{`+nodeJob+`})`, ""),
			"not_reporting": threshold("not_reporting", "unit_states_missing", expr.ExprTypeThresholdConditionsEvaluatorTypeGt, 0),
		}).
		// No series is the states being there.
		NoDataState(alertingv0alpha1.NoDataStateOk).
		ExecErrState(alertingv0alpha1.ExecErrStateError).
		NotificationSettings(toJade()))
}
