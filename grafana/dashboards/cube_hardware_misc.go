package dashboards

import (
	"github.com/grafana/grafana-foundation-sdk/go/common"
	"github.com/grafana/grafana-foundation-sdk/go/dashboard"
	"github.com/grafana/grafana-foundation-sdk/go/gauge"
	"github.com/grafana/grafana-foundation-sdk/go/timeseries"
)

func hardwareMisc() section {
	temperatureScale := thresholds(step(0, "green"), step(50, "orange"), step(60, "red"))
	return collapsed(row(344, "Hardware Misc", 37),
		hwGauge(322, "RAM Temperature", at(0, 38, 12, 10)).
			Min(0).
			Max(80).
			Thresholds(temperatureScale).
			ShowThresholdMarkers(false).
			WithTransformation(onlyFields(`.*DIMM.*`)).
			WithTransformation(renameFields(`(.*)DIMM(.*) TEMP`, `DIMM $2`)).
			Targets(targets(query("temperature", `ipmi_temperature_celsius{instance="$node"}`).LegendFormat("{{name}}"))),
		hwGauge(325, "Fan Speed", at(12, 38, 4, 10)).
			Max(18975).
			ColorScheme(colorBy(dashboard.FieldColorModeIdThresholds)).
			Thresholds(thresholds(step(0, "green"))).
			Targets(targets(query("fan_speed", `node_ipmi_speed_rpm{instance="$node"}`).LegendFormat("{{sensor}}"))),
		hwGauge(326, "Voltage", at(16, 38, 8, 10)).
			ColorScheme(colorBy(dashboard.FieldColorModeIdThresholds)).
			Thresholds(defaultThresholds).
			WithTransformation(onlyFields(`^[A-Z].*`)).
			Targets(targets(query("voltage", `ipmi_voltage_volts{instance="$node"}`).LegendFormat("{{name}}"))),
		hwGauge(158, "Disk Temperature", at(0, 48, 24, 10)).
			Min(0).
			Max(79).
			Thresholds(temperatureScale).
			ShowThresholdMarkers(false).
			Targets(targets(
				query("smart_temperature", `smartmon_temperature_celsius_raw_value`).LegendFormat("{{disk}}"),
				query("nvme_temperature", `nvme_temperature_celsius`).LegendFormat("{{device}}"),
			)),

		hwCPUTemperature(),
	)
}

// hwGauge is a gauge as Grafana sets up a new one: the latest value, no unit.
func hwGauge(id uint32, title string, pos dashboard.GridPos) *gauge.PanelBuilder {
	return gauge.NewPanelBuilder().
		Id(id).
		Title(title).
		GridPos(pos).
		Datasource(prom).
		ReduceOptions(lastValue()).
		Orientation(common.VizOrientationAuto).
		ShowThresholdLabels(false).
		ShowThresholdMarkers(true).
		Sizing(common.BarGaugeSizingAuto).
		MinVizWidth(75).
		MinVizHeight(75)
}

func hwCPUTemperature() *timeseries.PanelBuilder {
	return graph(321, "CPU Temperature", at(0, 58, 12, 10)).
		Unit("celsius").
		Min(0).
		Max(80).
		AxisLabel("temperature").
		AxisSoftMin(10).
		AxisSoftMax(80).
		FillOpacity(20).
		ShowPoints(common.VisibilityModeNever).
		Thresholds(dashboard.NewThresholdsConfigBuilder().
			Mode(dashboard.ThresholdsModePercentage).
			Steps([]dashboard.Threshold{step(0, "green"), step(80, "red")})).
		Legend(tableLegend("mean", "lastNotNull", "max", "min")).
		Tooltip(tooltip(common.TooltipDisplayModeMulti)).
		// FIXME: these regexes (`Critical*`, `Max*`) match the series by
		// accident of regex quantifiers, not by design. Kept as found.
		OverrideByRegexp(`/.*Critical*./`, append(fixedColor("#E24D42"), hwNoFill()...)).
		OverrideByRegexp(`/.*Max*./`, append(fixedColor("#EF843C"), hwNoFill()...)).
		WithTransformation(renameFields(`platform_coretemp_(.*) temp(.*)`, `CPU $1 Core $2`)).
		// FIXME: `/^Time*|^CPU*/` keeps only fields starting with Time or
		// CPU, so the IPMI `{{sensor}}` series (query C) never shows.
		WithTransformation(onlyFields(`/^Time*|^CPU*/`)).
		Targets(targets(
			query("hwmon_temperature", `node_hwmon_temp_celsius{instance="$node",job="$job"}`).IntervalFactor(2).LegendFormat("{{ chip }} {{ sensor }}"),
			query("cpu_critical", `avg(node_hwmon_temp_crit_celsius{instance="$node", job="$job"})`).IntervalFactor(2).LegendFormat("CPU Critical Temperature"),
			query("cpu_max", `avg(node_hwmon_temp_max_celsius{instance="$node", job="$job"})`).IntervalFactor(2).LegendFormat("CPU Max Temperature"),
			query("ipmi_temperature", `node_ipmi_temperature_celsius`).LegendFormat("{{sensor}}"),
		))
}

// hwNoFill is an override property drawing matched series without fill.
func hwNoFill() []dashboard.DynamicConfigValue {
	return []dashboard.DynamicConfigValue{{Id: "custom.fillOpacity", Value: 0}}
}
