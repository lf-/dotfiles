package dashboards

import (
	"github.com/grafana/grafana-foundation-sdk/go/cog"
	"github.com/grafana/grafana-foundation-sdk/go/common"
	"github.com/grafana/grafana-foundation-sdk/go/dashboard"
	"github.com/grafana/grafana-foundation-sdk/go/timeseries"
)

// diskDeviceColors are the per-device series colours the read/write disk
// panels share, in the order the overrides were written.
//
// FIXME: the `sdX_` patterns can't match any legend (those are `sda - Reads
// completed`, with no underscore after the device), and the second `sdd2`
// should presumably be `sde2`; since both `sdd2` entries match, the later
// colour wins. Kept as found.
var diskDeviceColors = []struct{ regexp, color string }{
	{`/.*sda_.*/`, "#7EB26D"},
	{`/.*sdb_.*/`, "#EAB839"},
	{`/.*sdc_.*/`, "#6ED0E0"},
	{`/.*sdd_.*/`, "#EF843C"},
	{`/.*sde_.*/`, "#E24D42"},
	{`/.*sda1.*/`, "#584477"},
	{`/.*sda2_.*/`, "#BA43A9"},
	{`/.*sda3_.*/`, "#F4D598"},
	{`/.*sdb1.*/`, "#0A50A1"},
	{`/.*sdb2.*/`, "#BF1B00"},
	{`/.*sdb3.*/`, "#E0752D"},
	{`/.*sdc1.*/`, "#962D82"},
	{`/.*sdc2.*/`, "#614D93"},
	{`/.*sdc3.*/`, "#9AC48A"},
	{`/.*sdd1.*/`, "#65C5DB"},
	{`/.*sdd2.*/`, "#F9934E"},
	{`/.*sdd3.*/`, "#EA6460"},
	{`/.*sde1.*/`, "#E0F9D7"},
	{`/.*sdd2.*/`, "#FCEACA"},
	{`/.*sde3.*/`, "#F9E2D2"},
}

// diskReadsBelowAxis draws series named *Read* under the axis (writes stay
// above), colours series per device, and hides series that are zero
// throughout from the legend and tooltip.
func diskReadsBelowAxis(p *timeseries.PanelBuilder) *timeseries.PanelBuilder {
	p = p.OverrideByRegexp("/.*Read.*/", belowAxis())
	for _, c := range diskDeviceColors {
		p = p.OverrideByRegexp(c.regexp, fixedColor(c.color))
	}
	return p.WithOverride(
		dashboard.MatcherConfig{Id: "byValue", Options: map[string]any{"op": "gte", "reducer": "allIsZero", "value": 0}},
		[]dashboard.DynamicConfigValue{{Id: "custom.hideFrom", Value: map[string]any{"legend": true, "tooltip": true, "viz": false}}},
	)
}

// diskLegend is the table legend the read/write disk panels use.
func diskLegend() *common.VizLegendOptionsBuilder {
	return tableLegend("mean", "lastNotNull", "max", "min")
}

func storageDisk() section {
	return collapsed(row(339, "Storage Disk", 8),
		graph(127, "I/O Utilization", at(0, 9, 12, 12)).
			Targets(targets(
				query("utilization", `rate(node_disk_io_time_seconds_total{instance="$node",job="$job",device=~"$diskdevices"} [$__rate_interval])`).IntervalFactor(2).LegendFormat("{{device}}"),
			)),
		graph(36, "Time Spent Doing I/Os", at(12, 9, 12, 12)).
			Description("Percentage of elapsed time during which I/O requests were issued to the device (bandwidth utilization for the device). Device saturation occurs when this value is close to 100% for devices serving requests serially.  But for devices  serving requests in parallel, such as RAID arrays and modern SSDs, this number does not reflect their performance limits.").
			// FIXME: a leftover of clicking a legend entry in the UI, which
			// hides every series but `sdc - IO`.
			Overrides([]cog.Builder[dashboard.DashboardFieldConfigSourceOverrides]{
				dashboard.NewDashboardFieldConfigSourceOverridesBuilder().
					SystemRef("hideSeriesFrom").
					Matcher(dashboard.MatcherConfig{Id: "byNames", Options: map[string]any{"mode": "exclude", "names": []any{"sdc - IO"}, "prefix": "All except:", "readOnly": true}}).
					Properties([]dashboard.DynamicConfigValue{{Id: "custom.hideFrom", Value: map[string]any{"legend": false, "tooltip": true, "viz": true}}}),
			}).
			Targets(targets(
				query("io", `rate(node_disk_io_time_seconds_total{instance="$node",job="$job", device=~"$diskdevices"}[$__rate_interval])`).IntervalFactor(4).LegendFormat("{{device}} - IO"),
				query("discard", `rate(node_disk_discard_time_seconds_total{instance="$node", job="$job", device=~"$diskdevices"}[$__rate_interval])`).IntervalFactor(4).LegendFormat("{{device}} - discard"),
			)),
		graph(42, "I/O Usage Read", at(0, 21, 12, 12)).
			Unit("bytes").
			Targets(targets(
				query("read", `rate(node_disk_read_bytes_total{instance="$node",job="$job",device=~"$diskdevices"}[$__rate_interval])`).IntervalFactor(2).LegendFormat("{{device}} "),
			)),
		graph(320, "I/O Usage Write", at(12, 21, 12, 12)).
			Unit("bytes").
			Targets(targets(
				query("written", `rate(node_disk_written_bytes_total{instance="$node",job="$job",device=~"$diskdevices"}[$__rate_interval])`).IntervalFactor(2).LegendFormat("{{device}} "),
			)),
		graph(133, "Disk R/W Merged", at(0, 33, 12, 10)).
			Description("The number of read and write requests merged per second that were queued to the device").
			Targets(targets(
				query("read_merged", `rate(node_disk_reads_merged_total{instance="$node", job="$job", device=~"$diskdevices"}[$__rate_interval])`).IntervalFactor(2).LegendFormat("{{device}} - Read merged"),
				query("write_merged", `rate(node_disk_writes_merged_total{instance="$node", job="$job", device=~"$diskdevices"}[$__rate_interval])`).IntervalFactor(2).LegendFormat("{{device}} - Write merged"),
			)),
		diskReadsBelowAxis(graph(33, "Disk R/W Data", at(12, 33, 12, 10))).
			Description("The number of bytes read from or written to the device per second").
			Unit("Bps").
			AxisLabel("bytes read (-) / write (+)").
			FillOpacity(20).ShowPoints(common.VisibilityModeNever).
			Legend(diskLegend()).
			Targets(targets(
				query("read", `rate(node_disk_read_bytes_total{instance="$node", job="$job", device=~"$diskdevices"}[$__rate_interval])`).IntervalFactor(4).LegendFormat("{{device}} - Read bytes"),
				query("written", `rate(node_disk_written_bytes_total{instance="$node", job="$job", device=~"$diskdevices"}[$__rate_interval])`).IntervalFactor(2).LegendFormat("{{device}} - Written bytes"),
			)),
		// FIXME: the read query selects `device!~"$diskdevices"` while the
		// write one and the divisor use `=~`, and no legend contains "Read",
		// so reads are never drawn below the axis either.
		diskReadsBelowAxis(graph(37, "Disk Average Wait Time", at(0, 43, 12, 10))).
			Description("The average time for requests issued to the device to be served. This includes the time spent by the requests in queue and the time spent servicing them.").
			Unit("s").
			AxisLabel("time. read (-) / write (+)").
			FillOpacity(30).ShowPoints(common.VisibilityModeNever).
			Thresholds(thresholds(baseStep("green"), step(80, "red"))).
			Tooltip(common.NewVizTooltipOptionsBuilder().Mode(common.TooltipDisplayModeSingle).Sort(common.SortOrderNone)).
			Legend(diskLegend()).
			Targets(targets(
				query("read_await", `rate(node_disk_read_time_seconds_total{instance="$node", job="$job", device!~"$diskdevices"}[$__rate_interval]) / rate(node_disk_reads_completed_total{instance="$node", job="$job", device=~"$diskdevices"}[$__rate_interval])`).IntervalFactor(4).LegendFormat("{{device}} - r_await"),
				query("write_await", `rate(node_disk_write_time_seconds_total{instance="$node", job="$job", device=~"$diskdevices"}[$__rate_interval]) / rate(node_disk_writes_completed_total{instance="$node", job="$job", device=~"$diskdevices"}[$__rate_interval])`).IntervalFactor(2).LegendFormat("{{device}} - w_await"),
			)),
		graph(35, "Average Queue Size", at(12, 43, 12, 10)).
			Description("The average queue length of the requests that were issued to the device").
			Thresholds(thresholds(baseStep("green"), step(80, "red"))).
			Tooltip(common.NewVizTooltipOptionsBuilder().Mode(common.TooltipDisplayModeSingle).Sort(common.SortOrderNone)).
			Targets(targets(
				query("weighted_io", `rate(node_disk_io_time_weighted_seconds_total{instance="$node", job="$job", device=~"$diskdevices"}[$__rate_interval])`).IntervalFactor(4).LegendFormat("{{device}}"),
			)),
		// FIXME: io_now is a gauge, so rate() of it is not the number of
		// outstanding requests the description promises.
		graph(34, "Instantaneous Queue Size", at(0, 53, 24, 8)).
			Description("The number of outstanding requests at the instant the sample was taken. Incremented as requests are given to appropriate struct request_queue and decremented as they finish.").
			Thresholds(thresholds(baseStep("green"), step(80, "red"))).
			Tooltip(common.NewVizTooltipOptionsBuilder().Mode(common.TooltipDisplayModeSingle).Sort(common.SortOrderNone)).
			Targets(targets(
				query("io_now", `rate(node_disk_io_now{instance="$node",job="$job",device=~"$diskdevices"}[$__rate_interval])`).IntervalFactor(4).LegendFormat("{{device}} - IO now"),
			)),
	)
}
