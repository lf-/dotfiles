package alerts

import (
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

// ZpoolUnhealthy fires for a pool on cube that isn't ONLINE.
func ZpoolUnhealthy() *resource.ManifestBuilder {
	return manifest("cffo5kjo5bk74a", alarms, alertingv0alpha1.NewAlertRuleBuilder().
		Title("zpool unhealthy").
		Trigger(alertingv0alpha1.NewIntervalTriggerBuilder().Interval("1h")).
		For("1h0m0s").
		Annotations(map[string]alertingv0alpha1.TemplateString{
			"summary":     "ZFS zpool unhealthy on cube",
			"description": "Disk replacement may be required!",
		}).
		Expressions(alertingv0alpha1.ExpressionMap{
			"A": instant("A", `zfs_pool_health{job="prometheus.scrape.zfs"}`, "{{pool}}"),
			"C": threshold("C", "A", expr.ExprTypeThresholdConditionsEvaluatorTypeNe, 0),
		}).
		NoDataState(alertingv0alpha1.NoDataStateNoData).
		ExecErrState(alertingv0alpha1.ExecErrStateError).
		NotificationSettings(toJade()).
		PanelRef(alertingv0alpha1.NewPanelRefBuilder().DashboardUID(cubeDashboard).PanelID(zpoolPanel)))
}
