package dashboards

import (
	"github.com/grafana/grafana-foundation-sdk/go/common"
	"github.com/grafana/grafana-foundation-sdk/go/dashboard"
	"github.com/grafana/grafana-foundation-sdk/go/timeseries"
)

// graph is a time series panel set up as Grafana sets up a new one: lines,
// no fill, classic palette, a list legend under it. Panels say only how they
// differ.
func graph(id uint32, title string, pos dashboard.GridPos) *timeseries.PanelBuilder {
	no := common.BoolOrFloat64{Bool: new(false)}
	return timeseries.NewPanelBuilder().
		Id(id).
		Title(title).
		GridPos(pos).
		Datasource(prom).
		ColorScheme(colorBy(dashboard.FieldColorModeIdPaletteClassic)).
		Thresholds(defaultThresholds).
		Legend(listLegend()).
		Tooltip(tooltip(common.TooltipDisplayModeSingle)).
		DrawStyle(common.GraphDrawStyleLine).
		LineInterpolation(common.LineInterpolationLinear).
		LineWidth(1).
		FillOpacity(0).
		GradientMode(common.GraphGradientModeNone).
		ShowPoints(common.VisibilityModeAuto).
		PointSize(5).
		BarAlignment(common.BarAlignmentCenter).
		BarWidthFactor(0.6).
		Stacking(stacking(common.StackingModeNone)).
		InsertNulls(no).
		SpanNulls(no).
		AxisPlacement(common.AxisPlacementAuto).
		AxisColorMode(common.AxisColorModeText).
		AxisCenteredZero(false).
		AxisBorderShow(false).
		ScaleDistribution(common.NewScaleDistributionConfigBuilder().Type(common.ScaleDistributionLinear)).
		ThresholdsStyle(common.NewGraphThresholdsStyleConfigBuilder().Mode(common.GraphThresholdsStyleModeOff)).
		HideFrom(common.NewHideSeriesConfigBuilder().Legend(false).Tooltip(false).Viz(false))
}

func listLegend() *common.VizLegendOptionsBuilder {
	return common.NewVizLegendOptionsBuilder().
		DisplayMode(common.LegendDisplayModeList).
		Placement(common.LegendPlacementBottom).
		ShowLegend(true)
}

// tableLegend is a legend table under the graph with a column per
// calculation (mean, lastNotNull, max, ...).
func tableLegend(calcs ...string) *common.VizLegendOptionsBuilder {
	return listLegend().DisplayMode(common.LegendDisplayModeTable).Calcs(calcs)
}

func tooltip(mode common.TooltipDisplayMode) *common.VizTooltipOptionsBuilder {
	return common.NewVizTooltipOptionsBuilder().Mode(mode).Sort(common.SortOrderNone).HideZeros(false)
}

func stacking(mode common.StackingMode) *common.StackingConfigBuilder {
	return common.NewStackingConfigBuilder().Mode(mode).Group("A")
}

// fixedColor is an override property colouring matched series one colour.
func fixedColor(color string) []dashboard.DynamicConfigValue {
	return []dashboard.DynamicConfigValue{{
		Id:    "color",
		Value: map[string]any{"mode": "fixed", "fixedColor": color},
	}}
}

// belowAxis is an override property drawing matched series downwards: the
// usual way to put reads under the axis and writes over it, or out and in.
func belowAxis() []dashboard.DynamicConfigValue {
	return []dashboard.DynamicConfigValue{{Id: "custom.transform", Value: "negative-Y"}}
}
