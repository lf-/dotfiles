package dashboards

import "github.com/grafana/grafana-foundation-sdk/go/common"

func systemProcesses() section {
	// FIXME: of these overrides only the Idle one matches a series; the
	// others name modes (`guest`), where the series are named for their
	// legends (`Guest - Time spent ...`). Kept as found.
	cpuColors := []struct{ series, color string }{
		{"Idle - Waiting for something to happen", "#052B51"},
		{"guest", "#9AC48A"},
		{"idle", "#052B51"},
		{"iowait", "#EAB839"},
		{"irq", "#BF1B00"},
		{"nice", "#C15C17"},
		{"softirq", "#E24D42"},
		{"steal", "#FCE2DE"},
		{"system", "#508642"},
		{"user", "#5195CE"},
	}
	cpu := graph(3, "CPU", at(0, 7, 12, 12)).
		Unit("short").
		Min(0).
		Max(100).
		AxisLabel("percentage").
		FillOpacity(40).
		ShowPoints(common.VisibilityModeNever).
		Stacking(stacking(common.StackingModeNormal)).
		Legend(tableLegend("mean", "lastNotNull", "max", "min").Width(250)).
		Tooltip(tooltip(common.TooltipDisplayModeMulti)).
		Targets(targets(
			query("system", `sum by (mode)(rate(node_cpu_seconds_total{mode="system",instance="$node",job="$job"}[$__rate_interval])) * 100`).
				Interval("10s").IntervalFactor(2).LegendFormat("System - Processes executing in kernel mode"),
			cpuMode("user", "User - Normal processes executing in user mode"),
			cpuMode("nice", "Nice - Niced processes executing in user mode"),
			cpuMode("idle", "Idle - Waiting for something to happen"),
			cpuMode("iowait", "Iowait - Waiting for I/O to complete"),
			cpuMode("irq", "Irq - Servicing interrupts"),
			cpuMode("softirq", "Softirq - Servicing softirqs"),
			cpuMode("steal", "Steal - Time spent in other operating systems when running in a virtualized environment"),
			cpuMode("guest", "Guest - Time spent running a virtual CPU for a guest operating system"),
		))
	for _, c := range cpuColors {
		cpu = cpu.OverrideByName(c.series, fixedColor(c.color))
	}

	return collapsed(row(337, "System Processes", 6),
		cpu,
		graph(148, "Processes  Forks", at(12, 7, 12, 12)).
			Targets(targets(
				query("forks", `rate(node_forks_total{instance="$node",job="$job"}[$__rate_interval])`).IntervalFactor(2).LegendFormat("Processes forks second"),
			)),
		graph(62, "Processes Status", at(0, 19, 12, 10)).
			Targets(targets(
				query("blocked", `node_procs_blocked{instance="$node",job="$job"}`).IntervalFactor(2).LegendFormat("Processes blocked waiting for I/O to complete"),
				query("running", `node_procs_running{instance="$node",job="$job"}`).IntervalFactor(2).LegendFormat("Processes in runnable state"),
			)),
		graph(305, "Process schedule stats Running / Waiting", at(12, 19, 12, 10)).
			Targets(targets(
				query("running", `rate(node_schedstat_running_seconds_total{instance="$node",job="$job"}[$__rate_interval])`).IntervalFactor(2).LegendFormat("CPU {{ cpu }} - seconds spent running a process"),
				query("waiting", `rate(node_schedstat_waiting_seconds_total{instance="$node",job="$job"}[$__rate_interval])`).IntervalFactor(2).LegendFormat("CPU {{ cpu }} - seconds spent by processing waiting for this CPU"),
			)),
	)
}

// cpuMode is the CPU panel's query for the share of time in one mode, named
// for the mode.
func cpuMode(mode, legend string) *prometheusQuery {
	return query(mode, `sum by (mode)(rate(node_cpu_seconds_total{mode='`+mode+`',instance="$node",job="$job"}[$__rate_interval])) * 100`).
		IntervalFactor(2).LegendFormat(legend)
}
