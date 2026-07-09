package dashboards

import (
	"github.com/grafana/grafana-foundation-sdk/go/cog"
	"github.com/grafana/grafana-foundation-sdk/go/common"
	"github.com/grafana/grafana-foundation-sdk/go/dashboard"
	"github.com/grafana/grafana-foundation-sdk/go/resource"
)

// Cube is the host dashboard for cube: node_exporter and ZFS. It began as a
// community TrueNAS/ZFS dashboard, so most of its shape is that one's.
func Cube() *resource.ManifestBuilder {
	d := dashboard.NewDashboardBuilder("Cube").
		Description("A generic ZFS based nas dashboard. Can be used with Truenas/ZFS").
		Tags([]string{"truenas", "node_exporter", "prometheus"}).
		Editable().
		Tooltip(dashboard.DashboardCursorSyncOff).
		Time("now-24h", "now").
		Timezone("browser").
		Refresh("1m").
		Timepicker(dashboard.NewTimePickerBuilder().
			RefreshIntervals([]string{"5s", "10s", "30s", "1m", "5m", "15m", "30m", "1h", "2h", "1d"})).
		FiscalYearStartMonth(0).
		LiveNow(false).
		Preload(false).
		Annotation(dashboard.NewAnnotationQueryBuilder().
			Name("Annotations & Alerts").
			Datasource(common.DataSourceRef{Type: new("grafana"), Uid: new("grafana")}).
			Enable(true).
			Hide(true).
			IconColor("rgba(0, 211, 255, 1)").
			Type("dashboard").
			BuiltIn(1)).
		Variables([]cog.Builder[dashboard.VariableModel]{
			labelValues("node", "Host:", "instance", prom, dashboard.VariableSortAlphabeticalAsc),
			// Not a selector: a regex of disk device names that the disk
			// panels interpolate, kept as a variable so it's set in one place.
			dashboard.NewCustomVariableBuilder("diskdevices").
				Hide(dashboard.VariableHideHideVariable).
				Values(dashboard.StringOrMap{String: new(diskDevices)}).
				Current(option(diskDevices)).
				Options([]dashboard.VariableOption{selected(option(diskDevices))}).
				AllowCustomValue(true).
				IncludeAll(false).
				Multi(false),
			// Unlike `node`, names no datasource uid; the default resolves
			// to the same Prometheus.
			labelValues("job", "Job Name", "job",
				common.DataSourceRef{Type: new("prometheus")},
				dashboard.VariableSortDisabled),
		})

	d = withSections(d,
		quickCPUMemDisk(),
		memoryMeminfo(),
		systemProcesses(),
		systemMisc(),
		storageDisk(),
		storageFilesystem(),
		networkTraffic(),
		networkSockstat(),
		networkNetstat(),
		hardwareMisc(),
		virtualization(),
	)

	return manifest("e3a8a6ec-9d93-4f68-bdb9-ee1f65d1769f", d)
}

// manifest wraps a dashboard for the dashboards API under the name (uid) it
// lives at in Grafana.
func manifest(name string, d *dashboard.DashboardBuilder) *resource.ManifestBuilder {
	m := resource.NewManifestBuilder().
		ApiVersion("dashboard.grafana.app/v1").
		Kind("Dashboard").
		Metadata(resource.NewMetadataBuilder().Name(name))
	spec, err := d.Build()
	if err != nil {
		return m.RecordError("spec", err)
	}
	return m.Spec(spec)
}

const diskDevices = "[a-z]+|nvme[0-9]+n[0-9]+"

// labelValues is a single-select variable over the values node_uname_info has
// for a label: which host, which scrape job.
func labelValues(name, label, of string, ds common.DataSourceRef, sort dashboard.VariableSort) *dashboard.QueryVariableBuilder {
	q := "label_values(node_uname_info," + of + ")"
	return dashboard.NewQueryVariableBuilder(name).
		Label(label).
		Hide(dashboard.VariableHideDontHide).
		Datasource(ds).
		Definition(q).
		Query(dashboard.StringOrMap{Map: map[string]any{
			"qryType": 1,
			"query":   q,
			"refId":   "PrometheusVariableQueryEditor-VariableQuery",
		}}).
		Refresh(dashboard.VariableRefreshOnDashboardLoad).
		Sort(sort).
		AllowCustomValue(true).
		IncludeAll(false).
		Multi(false)
}

func option(value string) dashboard.VariableOption {
	v := dashboard.StringOrArrayOfString{String: new(value)}
	return dashboard.VariableOption{Text: v, Value: v}
}

func selected(o dashboard.VariableOption) dashboard.VariableOption {
	o.Selected = new(true)
	return o
}
