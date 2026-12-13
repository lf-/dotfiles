package alerts

import "github.com/grafana/grafana-foundation-sdk/go/resource"

// All is every alert rule this repo manages.
func All() []*resource.ManifestBuilder {
	return []*resource.ManifestBuilder{
		ZpoolUnhealthy(),
		ZpoolNotReporting(),
		UnitFailed(),
		UnitStatesNotReporting(),
	}
}
