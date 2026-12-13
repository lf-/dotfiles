package alerts

import (
	"fmt"
	"strings"

	"github.com/grafana/grafana-foundation-sdk/go/alertingv0alpha1"
	"github.com/grafana/grafana-foundation-sdk/go/expr"
	"github.com/grafana/grafana-foundation-sdk/go/resource"
)

// cubeDashboard is the Cube dashboard (package dashboards), and zpoolPanel its
// zpool health table.
const (
	cubeDashboard = "e3a8a6ec-9d93-4f68-bdb9-ee1f65d1769f"
	zpoolPanel    = 334
)

// cubePools are the pools cube should always have imported.
var cubePools = []string{"tank", "zroot"}

const zfsJob = `job="prometheus.scrape.zfs"`

// poolHealth names zfs_exporter's zfs_pool_health codes, in order from 0 (see
// poolHealthCode in its collector/transform.go).
var poolHealth = []string{"ONLINE", "DEGRADED", "FAULTED", "OFFLINE", "UNAVAIL", "REMOVED", "SUSPENDED"}

// ZpoolUnhealthy fires for a pool on cube that isn't ONLINE. A pool it can't
// see at all is ZpoolNotReporting's to report, not this one's: so it isn't
// mistaken for a failing disk.
func ZpoolUnhealthy() *resource.ManifestBuilder {
	return manifest("cffo5kjo5bk74a", alarms, alertingv0alpha1.NewAlertRuleBuilder().
		Title("zpool unhealthy").
		Trigger(alertingv0alpha1.NewIntervalTriggerBuilder().Interval("1h")).
		For("1h0m0s").
		Annotations(map[string]alertingv0alpha1.TemplateString{
			"summary":     alertingv0alpha1.TemplateString("zpool {{ $labels.pool }} on cube is " + healthName("$values.health.Value")),
			"description": "Disk replacement may be required! See `zpool status {{ $labels.pool }}` on cube.",
		}).
		Expressions(alertingv0alpha1.ExpressionMap{
			"health":    instant("health", `zfs_pool_health{`+zfsJob+`}`, "{{pool}}"),
			"unhealthy": threshold("unhealthy", "health", expr.ExprTypeThresholdConditionsEvaluatorTypeNe, 0),
		}).
		NoDataState(alertingv0alpha1.NoDataStateOk).
		ExecErrState(alertingv0alpha1.ExecErrStateError).
		NotificationSettings(toJade()).
		PanelRef(alertingv0alpha1.NewPanelRefBuilder().DashboardUID(cubeDashboard).PanelID(zpoolPanel)))
}

// ZpoolNotReporting fires for each of cubePools with no health in Prometheus.
// That is cube down, its zfs exporter or Alloy not running, or the pool not
// imported: nothing says the disks are at fault, but nothing watches them
// either.
func ZpoolNotReporting() *resource.ManifestBuilder {
	absent := make([]string, len(cubePools))
	for i, pool := range cubePools {
		// absent() of equality matchers carries them as its labels, so each
		// missing pool is a series, and an alert, of its own.
		absent[i] = fmt.Sprintf(`absent(zfs_pool_health{%s, pool=%q})`, zfsJob, pool)
	}
	return manifest("cube-zpool-not-reporting", inAlarmsFolder, alertingv0alpha1.NewAlertRuleBuilder().
		Title("zpool not reporting").
		Trigger(alertingv0alpha1.NewIntervalTriggerBuilder().Interval("1h")).
		For("1h0m0s").
		Annotations(map[string]alertingv0alpha1.TemplateString{
			"summary": "cube isn't reporting the health of zpool {{ $labels.pool }}",
			"description": "Either cube is down, its zfs exporter or Alloy isn't running " +
				"(`up{" + zfsJob + "}` says which), or the pool isn't imported. " +
				"The disks may be fine; nothing is watching them.",
		}).
		Expressions(alertingv0alpha1.ExpressionMap{
			"missing":       instant("missing", strings.Join(absent, " or "), "{{pool}}"),
			"not_reporting": threshold("not_reporting", "missing", expr.ExprTypeThresholdConditionsEvaluatorTypeGt, 0),
		}).
		// No series is every pool reporting.
		NoDataState(alertingv0alpha1.NoDataStateOk).
		ExecErrState(alertingv0alpha1.ExecErrStateError).
		NotificationSettings(toJade()).
		PanelRef(alertingv0alpha1.NewPanelRefBuilder().DashboardUID(cubeDashboard).PanelID(zpoolPanel)))
}

// healthName is a template that names the zfs_pool_health code in value.
func healthName(value string) string {
	var b strings.Builder
	for code, name := range poolHealth {
		if code == 0 {
			fmt.Fprintf(&b, "{{ if eq %s 0.0 }}%s", value, name)
		} else {
			fmt.Fprintf(&b, "{{ else if eq %s %d.0 }}%s", value, code, name)
		}
	}
	fmt.Fprintf(&b, "{{ else }}in health state {{ %s }}{{ end }}", value)
	return b.String()
}
