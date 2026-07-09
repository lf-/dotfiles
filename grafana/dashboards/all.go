package dashboards

import "github.com/grafana/grafana-foundation-sdk/go/resource"

// All is every dashboard this repo manages.
func All() []*resource.ManifestBuilder {
	return []*resource.ManifestBuilder{
		Cube(),
	}
}
