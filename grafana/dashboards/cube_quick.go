package dashboards

import (
	"github.com/grafana/grafana-foundation-sdk/go/common"
	"github.com/grafana/grafana-foundation-sdk/go/dashboard"
	"github.com/grafana/grafana-foundation-sdk/go/gauge"
	"github.com/grafana/grafana-foundation-sdk/go/stat"
)

func quickCPUMemDisk() section {
	return expanded(row(335, "Quick CPU / Mem / Disk", 0),
		// FIXME: the numerator collapses to one series with no `cpu` label,
		// so this is always 100 / cores whatever the load. Kept as found.
		percentGauge(20, "CPU Busy", at(0, 1, 3, 4)).
			Description("Busy state of all CPU cores together").
			Targets(targets(query("cpu_busy", `(count(count by(cpu) (avg(sum by(mode) (rate(node_cpu_seconds_total{instance="$node", job="$job", mode="idle", instance="$node", job="$job"}[$__rate_interval]))))) * 100) / count(count by(cpu) (node_cpu_seconds_total{instance="$node", job="$job"}))`))),
		percentGauge(155, "Sys Load (5m avg)", at(3, 1, 3, 4)).
			Description("Busy state of all CPU cores together (5 min average)").
			Targets(targets(query("load5", `avg(node_load5{instance="$node",job="$job"}) /  count(count(node_cpu_seconds_total{instance="$node",job="$job"}) by (cpu)) * 100`))),
		percentGauge(19, "Sys Load (15m avg)", at(6, 1, 3, 4)).
			Description("Busy state of all CPU cores together (15 min average)").
			Targets(targets(query("load15", `avg(node_load15{instance="$node",job="$job"}) /  count(count(node_cpu_seconds_total{instance="$node",job="$job"}) by (cpu)) * 100`))),
		percentGauge(328, "RAM Used", at(9, 1, 3, 4)).
			Description("Non available RAM memory").
			Decimals(0).
			Mappings(nil).
			Thresholds(trafficLight(80, 90)).
			Targets(targets(
				// Used = total - free, which counts cache as used: hidden in
				// favour of used, which doesn't.
				query("used_with_cache", `((node_memory_MemTotal_bytes{instance="$node",job="$job"} - node_memory_MemFree_bytes{instance="$node",job="$job"}) / (node_memory_MemTotal_bytes{instance="$node",job="$job"} )) * 100`).Hide(true),
				query("used", `100 - ((node_memory_MemAvailable_bytes{instance="$node",job="$job"} * 100) / node_memory_MemTotal_bytes{instance="$node",job="$job"})`),
			)),
		percentGauge(329, "SWAP Used", at(12, 1, 3, 4)).
			Description("Used Swap").
			Mappings(nil).
			Thresholds(defaultThresholds).
			Orientation(common.VizOrientationAuto).
			Targets(targets(query("swap_used", `((node_memory_SwapTotal_bytes{instance="$node",job="$job"} - node_memory_SwapFree_bytes{instance="$node",job="$job"}) / (node_memory_SwapTotal_bytes{instance="$node",job="$job"} )) * 100`))),
		percentGauge(154, "Root FS Used", at(15, 1, 3, 4)).
			Description("Used Root FS").
			Thresholds(trafficLight(80, 90)).
			Targets(targets(query("root_used", `100 - (node_filesystem_free_bytes{instance="$node", job="$job", mountpoint="/"} * 100) / node_filesystem_size_bytes{instance="$node", job="$job", mountpoint="/"}`))),

		bigNumber(330, "CPU Cores", at(18, 1, 2, 2)).
			Description("Total number of CPU cores").
			Unit("short").
			Targets(targets(query("cores", `count(count(node_cpu_seconds_total{instance="$node",job="$job"}) by (cpu))`))),
		bigNumber(15, "Uptime", at(20, 1, 4, 2)).
			Description("System uptime").
			Unit("s").
			Decimals(1).
			Targets(targets(query("uptime", `node_time_seconds{instance="$node",job="$job"} - node_boot_time_seconds{instance="$node",job="$job"}`).IntervalFactor(2))),
		bigNumber(331, "RootFS Total", at(18, 3, 2, 2)).
			Description("Total RootFS").
			Unit("bytes").
			Decimals(0).
			Thresholds(trafficLight(70, 90)).
			Targets(targets(query("root_size", `node_filesystem_size_bytes{instance="$node",job="$job",mountpoint="/",fstype!="rootfs"}`))),
		bigNumber(75, "RAM Total", at(20, 3, 2, 2)).
			Description("Total RAM").
			Unit("bytes").
			Decimals(0).
			Targets(targets(query("ram_total", `node_memory_MemTotal_bytes{instance="$node",job="$job"}`))),
		bigNumber(332, "SWAP Total", at(22, 3, 2, 2)).
			Description("Total SWAP").
			Unit("bytes").
			Decimals(0).
			Targets(targets(query("swap_total", `node_memory_SwapTotal_bytes{instance="$node",job="$job"}`))),
	)
}

// percentGauge is a 0-100% gauge of a single latest value, on the
// green/amber/red scale at 85 and 95.
func percentGauge(id uint32, title string, pos dashboard.GridPos) *gauge.PanelBuilder {
	return gauge.NewPanelBuilder().
		Id(id).
		Title(title).
		GridPos(pos).
		Datasource(prom).
		Unit("percent").
		Min(0).
		Max(100).
		ColorScheme(colorBy(dashboard.FieldColorModeIdThresholds)).
		Thresholds(trafficLight(85, 95)).
		Mappings(nullAsNA).
		ReduceOptions(lastValue()).
		Orientation(common.VizOrientationHorizontal).
		ShowThresholdLabels(false).
		ShowThresholdMarkers(true).
		Sizing(common.BarGaugeSizingAuto).
		MinVizWidth(75).
		MinVizHeight(75).
		Text(common.NewVizTextDisplayOptionsBuilder())
}

// bigNumber is a stat panel showing one latest value as plain text: no
// sparkline, no colouring.
func bigNumber(id uint32, title string, pos dashboard.GridPos) *stat.PanelBuilder {
	return stat.NewPanelBuilder().
		Id(id).
		Title(title).
		GridPos(pos).
		Datasource(prom).
		MaxDataPoints(100).
		ColorScheme(colorBy(dashboard.FieldColorModeIdThresholds)).
		Thresholds(defaultThresholds).
		Mappings(nullAsNA).
		ReduceOptions(lastValue()).
		Orientation(common.VizOrientationHorizontal).
		ColorMode(common.BigValueColorModeNone).
		GraphMode(common.BigValueGraphModeNone).
		JustifyMode(common.BigValueJustifyModeAuto).
		TextMode(common.BigValueTextModeAuto).
		PercentChangeColorMode(common.PercentChangeColorModeStandard).
		ShowPercentChange(false).
		WideLayout(true)
}
