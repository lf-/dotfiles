package dashboards

import (
	"github.com/grafana/grafana-foundation-sdk/go/bargauge"
	"github.com/grafana/grafana-foundation-sdk/go/common"
	"github.com/grafana/grafana-foundation-sdk/go/dashboard"
	"github.com/grafana/grafana-foundation-sdk/go/prometheus"
	"github.com/grafana/grafana-foundation-sdk/go/table"
	"github.com/grafana/grafana-foundation-sdk/go/timeseries"
)

func storageFilesystem() section {
	return expanded(row(340, "Storage Filesystem", 9),
		bargauge.NewPanelBuilder().
			Id(43).
			Title("ZFS Pools Available Space").
			GridPos(at(0, 10, 8, 8)).
			Datasource(prom).
			Unit("percentunit").
			Max(1).
			ColorScheme(colorBy(dashboard.FieldColorModeIdContinuousGrYlRd)).
			Thresholds(defaultThresholds).
			ReduceOptions(lastValue()).
			Orientation(common.VizOrientationHorizontal).
			DisplayMode(common.BarGaugeDisplayModeLcd).
			ValueMode(common.BarGaugeValueModeColor).
			NamePlacement(common.BarGaugeNamePlacementAuto).
			Sizing(common.BarGaugeSizingAuto).
			ShowUnfilled(true).
			MinVizWidth(0).
			MinVizHeight(10).
			MaxVizHeight(300).
			Legend(listLegend().ShowLegend(false)).
			Targets(targets(query("used", `1-(zfs_pool_free_bytes{instance="zfs"}/zfs_pool_size_bytes{instance="zfs"})`).
				IntervalFactor(2).LegendFormat("{{pool}}"))),

		zfsARCRequests(317, "ARC Requests Demand Metadata", at(8, 10, 8, 8),
			"node_zfs_arc_demand_metadata_hits", "node_zfs_arc_demand_metadata_misses", "10000"),
		zfsARCRequests(318, "ARC Requests Prefetch Data", at(16, 10, 8, 8),
			"node_zfs_arc_prefetch_data_hits", "node_zfs_arc_prefetch_data_misses", "1000000"),

		graph(314, "ARC Size", at(0, 18, 8, 8)).
			Unit("decbytes").
			Targets(targets(
				query("arc", `node_zfs_arc_size{instance="$node"}`).LegendFormat("Arc"),
				query("l2arc", `node_zfs_arc_l2_asize{instance="$node"}`).LegendFormat("l2"),
			)),

		zfsARCRequests(315, "ARC Requests Demand Data", at(8, 18, 8, 8),
			"node_zfs_arc_demand_data_hits", "node_zfs_arc_demand_data_misses", "1000000"),
		zfsARCRequests(319, "ARC Requests Prefetch Metadata", at(16, 18, 8, 8),
			"node_zfs_arc_prefetch_metadata_hits", "node_zfs_arc_prefetch_metadata_misses", "10000"),

		table.NewPanelBuilder().
			Id(334).
			Title("zpool health").
			GridPos(at(0, 26, 12, 8)).
			Datasource(prom).
			ColorScheme(colorBy(dashboard.FieldColorModeIdThresholds)).
			Thresholds(defaultThresholds).
			CellHeight(common.TableCellHeightSm).
			CellOptions(common.TableCellOptions{TableAutoCellOptions: common.NewTableAutoCellOptions()}).
			ShowHeader(true).
			OverrideByName("Time", zfsHidden()).
			OverrideByName("__name__", zfsHidden()).
			OverrideByName("instance", zfsHidden()).
			OverrideByName("job", zfsHidden()).
			Targets(targets(
				prometheus.NewDataqueryBuilder().
					Datasource(prom).
					Expr(`zfs_pool_health{job="prometheus.scrape.zfs"}`).
					Format(prometheus.PromQueryFormatTable).
					Instant().
					LegendFormat("{{pool}}").
					RefId("health"),
			)),
	)
}

// zfsARCRequests is an ARC hit/miss graph. The counters are scaled down by
// `divisor`.
func zfsARCRequests(id uint32, title string, pos dashboard.GridPos, hits, misses, divisor string) *timeseries.PanelBuilder {
	return graph(id, title, pos).
		AxisLabel("Requests").
		Unit("short").
		Targets(targets(
			query("hits", hits+`{instance="$node"}/`+divisor).LegendFormat("Hit"),
			query("misses", misses+`{instance="$node"}/`+divisor).LegendFormat("MIss"),
		))
}

// zfsHidden hides a column of the table.
func zfsHidden() []dashboard.DynamicConfigValue {
	return []dashboard.DynamicConfigValue{{Id: "custom.hideFrom.viz", Value: true}}
}
