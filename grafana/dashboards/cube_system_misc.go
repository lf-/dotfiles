package dashboards

import "github.com/grafana/grafana-foundation-sdk/go/common"

func systemMisc() section {
	return collapsed(row(338, "System Misc", 7),
		graph(8, "Context Switches / Interrupts", at(0, 8, 12, 10)).
			Targets(targets(
				query("context_switches", `rate(node_context_switches_total{instance="$node",job="$job"}[$__rate_interval])`).IntervalFactor(2).LegendFormat("Context switches"),
				query("interrupts", `rate(node_intr_total{instance="$node",job="$job"}[$__rate_interval])`).IntervalFactor(2).LegendFormat("Interrupts"),
			)),
		graph(7, "System Load", at(12, 8, 12, 10)).
			Targets(targets(
				query("load1", `node_load1{instance="$node",job="$job"}`).IntervalFactor(4).LegendFormat("Load 1m"),
				query("load5", `node_load5{instance="$node",job="$job"}`).IntervalFactor(4).LegendFormat("Load 5m"),
				query("load15", `node_load15{instance="$node",job="$job"}`).IntervalFactor(4).LegendFormat("Load 15m"),
			)),
		graph(151, "Entropy", at(0, 18, 12, 10)).
			Targets(targets(
				query("entropy", `node_entropy_available_bits{instance="$node",job="$job"}`).IntervalFactor(2).LegendFormat("Entropy available to random number generators"),
			)),
		graph(306, "Schedule timeslices executed by each cpu", at(12, 18, 12, 10)).
			Targets(targets(
				query("timeslices", `rate(node_schedstat_timeslices_total{instance="$node",job="$job"}[$__rate_interval])`).IntervalFactor(2).LegendFormat("CPU {{ cpu }}"),
			)),
		// Same shape as the Disk R/W Data panel, but IOps.
		diskReadsBelowAxis(graph(9, "Disk IOps Completed", at(0, 28, 12, 10))).
			Description("The number (after merges) of I/O requests completed per second for the device").
			Unit("iops").
			AxisLabel("IO read (-) / write (+)").
			FillOpacity(20).ShowPoints(common.VisibilityModeNever).
			Legend(diskLegend()).
			Targets(targets(
				query("reads_completed", `rate(node_disk_reads_completed_total{instance="$node", job="$job", device=~"$diskdevices"}[$__rate_interval])`).IntervalFactor(4).LegendFormat("{{device}} - Reads completed"),
				query("writes_completed", `rate(node_disk_writes_completed_total{instance="$node", job="$job", device=~"$diskdevices"}[$__rate_interval])`).IntervalFactor(2).LegendFormat("{{device}} - Writes completed"),
			)),
	)
}
