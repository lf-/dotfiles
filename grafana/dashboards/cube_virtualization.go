package dashboards

import (
	"github.com/grafana/grafana-foundation-sdk/go/common"
	"github.com/grafana/grafana-foundation-sdk/go/dashboard"
	"github.com/grafana/grafana-foundation-sdk/go/stat"
	"github.com/grafana/grafana-foundation-sdk/go/timeseries"
)

func virtualization() section {
	return collapsed(row(345, "Virtualization", 38),
		virtGraph(23, "CPU Time seconds", at(0, 39, 8, 8)).
			Unit("short").
			Decimals(2).
			FillOpacity(10).
			ShowPoints(common.VisibilityModeNever).
			Legend(tableLegend("mean", "lastNotNull").Width(300)).
			Targets(targets(
				query("cpu_time", `sum(irate(libvirt_domain_info_cpu_time_seconds_total{instance=~"$node"}[5m]))`).LegendFormat("CPU Time seconds"),
			)),
		virtGraph(24, "Memory Usage", at(8, 39, 8, 8)).
			Unit("bytes").
			// FIXME: an empty filterFieldsByName filters nothing.
			WithTransformation(dashboard.DataTransformerConfig{Id: "filterFieldsByName", Options: map[string]any{}}).
			Targets(targets(
				query("memory_usage", `sum(libvirt_domain_info_memory_usage_bytes{instance="$node"})`).LegendFormat("Memory Usage"),
				query("maximum_memory", `sum(libvirt_domain_info_maximum_memory_bytes{instance="$node"})`).LegendFormat("Maxumum Allocated Usage"),
			)),
		virtGraph(27, "Percentage memory used", at(16, 39, 8, 8)).
			Unit("percentunit").
			Targets(targets(
				query("memory_used", `libvirt_domain_info_memory_usage_bytes{instance="$node"} / libvirt_domain_info_maximum_memory_bytes{instance="$node"}`).LegendFormat("{{domain}}"),
			)),

		virtStat(6, "vCPU Allocation", at(0, 47, 8, 4)).
			ColorMode(common.BigValueColorModeValue).
			GraphMode(common.BigValueGraphModeArea).
			ReduceOptions(common.NewReduceDataOptionsBuilder().Values(false).Calcs([]string{"last"})).
			Targets(targets(query("vcpus", `libvirt_domain_info_virtual_cpus{instance="$node"}`).LegendFormat("{{domain}}"))),
		virtGraph(21, "Block Read/Write Request", at(8, 47, 8, 8)).
			Unit("reqps").
			FillOpacity(10).
			ShowPoints(common.VisibilityModeNever).
			Legend(tableLegend("mean", "lastNotNull").Width(300)).
			Targets(targets(
				query("read_requests", `sum(irate(libvirt_domain_block_stats_read_requests_total{instance="$node"}[5m]))`).LegendFormat("Read Requests"),
				query("write_requests", `sum(irate(libvirt_domain_block_stats_write_requests_total{instance="$node"}[5m]))`).LegendFormat("Write  Requests"),
			)),
		virtGraph(2, "Block Read/Write Bytes", at(16, 47, 8, 8)).
			Unit("bytes").
			FillOpacity(10).
			ShowPoints(common.VisibilityModeNever).
			Legend(tableLegend("mean", "lastNotNull").Width(300)).
			Targets(targets(
				query("read", `sum(irate(libvirt_domain_block_stats_read_bytes_total{instance="$node"}[5m]))`).LegendFormat("Read"),
				query("write", `sum(irate(libvirt_domain_block_stats_write_bytes_total{instance="$node"}[5m]))`).LegendFormat("Write "),
			)),
		virtStat(25, "Domain Status", at(0, 51, 8, 4)).
			Unit("bool_on_off").
			ColorMode(common.BigValueColorModeBackground).
			GraphMode(common.BigValueGraphModeNone).
			// FIXME: an empty filterFieldsByName filters nothing.
			WithTransformation(dashboard.DataTransformerConfig{Id: "filterFieldsByName", Options: map[string]any{}}).
			Targets(targets(query("state", `libvirt_domain_state_code{instance="$node"}`).LegendFormat("{{domain}}"))),

		virtGraph(11, "interface_stats_bytes", at(0, 55, 8, 10)).
			Unit("Bps").
			Min(0).
			FillOpacity(10).
			ShowPoints(common.VisibilityModeNever).
			Legend(tableLegend("mean", "lastNotNull").Width(300)).
			Targets(targets(
				query("rx", `sum(irate(libvirt_domain_interface_stats_receive_bytes_total{instance="$node"}[5m]))`).LegendFormat("RX "),
				query("tx", `sum(irate(libvirt_domain_interface_stats_transmit_bytes_total{instance="$node"}[5m]))`).LegendFormat("TX"),
			)),
		virtPacketGraph(14, "Interface PPS", at(8, 55, 8, 10)).
			Targets(targets(
				query("rx_packets", `sum(irate(libvirt_domain_interface_stats_receive_packets_total{instance="$node"}[5m]))`).LegendFormat("RX Packets"),
				query("tx_packets", `sum(irate(libvirt_domain_interface_stats_transmit_packets_total{instance="$node"}[5m]))`).LegendFormat("TX Packets"),
			)),
		virtPacketGraph(13, "Interface Error/Drop", at(16, 55, 8, 10)).
			Targets(targets(
				query("rx_drop", `sum(irate(libvirt_domain_interface_stats_receive_drops_total{instance="$node"}[5m]))`).LegendFormat("RX Drop"),
				query("tx_drop", `sum(irate(libvirt_domain_interface_stats_transmit_drops_total{instance="$node"} [5m]))`).LegendFormat("TX Drop"),
				query("rx_error", `sum(irate(libvirt_domain_interface_stats_receive_errors_total{instance="$node"} [5m]))`).LegendFormat("RX Error"),
				query("tx_error", `sum(irate(libvirt_domain_interface_stats_transmit_errors_total{instance="$node"} [5m]))`).LegendFormat("TX Error"),
			)),
	)
}

// virtGraph is a time series with a table legend of the last value.
func virtGraph(id uint32, title string, pos dashboard.GridPos) *timeseries.PanelBuilder {
	return graph(id, title, pos).Legend(tableLegend("lastNotNull"))
}

// virtPacketGraph is a packets-per-second graph of whole packets.
func virtPacketGraph(id uint32, title string, pos dashboard.GridPos) *timeseries.PanelBuilder {
	return graph(id, title, pos).
		Unit("pps").
		Decimals(0).
		Min(0).
		FillOpacity(10).
		ShowPoints(common.VisibilityModeNever).
		Legend(tableLegend("mean", "lastNotNull").Width(300))
}

// virtStat is a stat panel as Grafana sets up a new one, with its latest value
// and no mappings.
func virtStat(id uint32, title string, pos dashboard.GridPos) *stat.PanelBuilder {
	return stat.NewPanelBuilder().
		Id(id).
		Title(title).
		GridPos(pos).
		Datasource(prom).
		Thresholds(defaultThresholds).
		ReduceOptions(lastValue()).
		Orientation(common.VizOrientationAuto).
		ColorMode(common.BigValueColorModeValue).
		GraphMode(common.BigValueGraphModeArea).
		JustifyMode(common.BigValueJustifyModeAuto).
		TextMode(common.BigValueTextModeAuto).
		PercentChangeColorMode(common.PercentChangeColorModeStandard).
		ShowPercentChange(false).
		WideLayout(true)
}
