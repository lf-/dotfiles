package dashboards

import (
	"github.com/grafana/grafana-foundation-sdk/go/common"
	"github.com/grafana/grafana-foundation-sdk/go/dashboard"
	"github.com/grafana/grafana-foundation-sdk/go/gauge"
	"github.com/grafana/grafana-foundation-sdk/go/timeseries"
)

// netRealNics keeps the ethernet, bond and bridge interfaces, hiding lo and
// virtual ones.
const netRealNics = `^Time|^bond.*|^br.*|^eth.*|^en.*`

func networkTraffic() section {
	return collapsed(row(341, "Network Traffic", 34),
		netInOut(84, "Network Traffic", at(0, 35, 12, 12)).
			AxisLabel("bits out (-) / in (+)").
			Unit("bps").
			FillOpacity(40).
			Legend(tableLegend("mean", "lastNotNull", "max", "min")).
			Transformations([]dashboard.DataTransformerConfig{onlyFields(`/^Time*|^en*|^bond*|^br*/`)}).
			Targets(targets(
				query("receive", `rate(node_network_receive_bytes_total{instance="$node", job="$job"}[$__rate_interval]) * 8 > 0`).
					IntervalFactor(2).LegendFormat("{{device}} - Receive"),
				query("transmit", `rate(node_network_transmit_bytes_total{instance="$node",job="$job"}[$__rate_interval])*8 > 0`).
					IntervalFactor(2).LegendFormat("{{device}} - Transmit"),
			)),
		netInOut(60, "Network Traffic by Packets", at(12, 35, 12, 12)).
			AxisLabel("packets out (-) / in (+)").
			Unit("pps").
			FillOpacity(20).
			Legend(tableLegend("mean", "lastNotNull", "max", "min").Width(300)).
			Transformations([]dashboard.DataTransformerConfig{onlyFields(netRealNics)}).
			Targets(targets(
				query("receive", `rate(node_network_receive_packets_total{instance="$node",job="$job"}[$__rate_interval]) > 0`).
					IntervalFactor(2).LegendFormat("{{device}} - Receive"),
				query("transmit", `rate(node_network_transmit_packets_total{instance="$node",job="$job"}[$__rate_interval]) > 0`).
					IntervalFactor(2).LegendFormat("{{device}} - Transmit"),
			)),

		graph(143, "Network Traffic Drop", at(0, 47, 12, 10)).
			Legend(tableLegend("lastNotNull")).
			Transformations([]dashboard.DataTransformerConfig{onlyFields(netRealNics)}).
			Targets(targets(
				query("receive_drop", `rate(node_network_receive_drop_total{instance="$node",job="$job"}[$__rate_interval]) > 0`).
					IntervalFactor(2).LegendFormat("{{device}} - Receive drop"),
				query("transmit_drop", `rate(node_network_transmit_drop_total{instance="$node",job="$job"}[$__rate_interval]) > 0`).
					IntervalFactor(2).LegendFormat("{{device}} - Transmit drop"),
			)),
		graph(280, "Speed", at(12, 47, 12, 10)).
			Unit("bytes").
			Legend(tableLegend("lastNotNull")).
			Transformations([]dashboard.DataTransformerConfig{onlyFields(netRealNics)}).
			Targets(targets(
				query("speed", `node_network_speed_bytes{instance="$node",job="$job"}`).
					IntervalFactor(2).LegendFormat("{{ device }} - Speed"),
			)),
		netPanelNullBase(146, "Network Traffic Multicast", at(0, 57, 12, 10)).
			Legend(tableLegend("lastNotNull")).
			Transformations([]dashboard.DataTransformerConfig{onlyFields(netRealNics)}).
			Targets(targets(
				query("receive_multicast", `rate(node_network_receive_multicast_total{instance="$node",job="$job"}[$__rate_interval]) > 0`).
					IntervalFactor(2).LegendFormat("{{device}} - Receive multicast"),
			)),
		netPanelNullBase(230, "ARP Entries", at(12, 57, 12, 10)).
			Targets(targets(
				query("arp_entries", `node_arp_entries{instance="$node",job="$job"}`).
					IntervalFactor(2).LegendFormat("{{ device }} - ARP entries"),
			)),

		gauge.NewPanelBuilder().
			Id(309).
			Title("Physical Link State").
			GridPos(at(0, 67, 12, 4)).
			Datasource(prom).
			ColorScheme(colorBy(dashboard.FieldColorModeIdThresholds)).
			Thresholds(thresholds(baseStep("green"), step(80, "red"))).
			ReduceOptions(lastValue()).
			Orientation(common.VizOrientationAuto).
			ShowThresholdLabels(false).
			ShowThresholdMarkers(true).
			Sizing(common.BarGaugeSizingAuto).
			MinVizWidth(75).
			MinVizHeight(75).
			Transformations([]dashboard.DataTransformerConfig{onlyFields(netRealNics)}).
			Targets(targets(
				query("carrier", `node_network_carrier{instance="$node",job="$job"}`).LegendFormat("{{device}} "),
			)),
	)
}

// netInOut is a graph of traffic in (up) and out (down), with the colours
// and flip the original dashboard gave its per-interface series.
func netInOut(id uint32, title string, pos dashboard.GridPos) *timeseries.PanelBuilder {
	return graph(id, title, pos).
		ShowPoints(common.VisibilityModeNever).
		Tooltip(tooltip(common.TooltipDisplayModeMulti)).
		// FIXME: these series names (receive_packets_eth0 ...) are not what
		// the queries' legends produce, so the four colours never apply.
		OverrideByName("receive_packets_eth0", fixedColor("#7EB26D")).
		OverrideByName("receive_packets_lo", fixedColor("#E24D42")).
		OverrideByName("transmit_packets_eth0", fixedColor("#7EB26D")).
		OverrideByName("transmit_packets_lo", fixedColor("#E24D42")).
		OverrideByRegexp("/.*Trans.*/", belowAxis())
}

// netPanelNullBase is a plain graph whose threshold scale starts at null
// (written by an older Grafana than the other panels') and whose tooltip
// lacks hideZeros.
func netPanelNullBase(id uint32, title string, pos dashboard.GridPos) *timeseries.PanelBuilder {
	return graph(id, title, pos).
		Thresholds(thresholds(baseStep("green"), step(80, "red"))).
		Tooltip(common.NewVizTooltipOptionsBuilder().Mode(common.TooltipDisplayModeSingle).Sort(common.SortOrderNone))
}
