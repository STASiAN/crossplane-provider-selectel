package config

import (
	"sort"

	"github.com/crossplane/upjet/v2/pkg/config"
)

// NoLateInitOfExclusiveArguments keeps upjet from copying the observed value
// of a computed argument into spec.forProvider when the Terraform schema
// declares the argument mutually exclusive with another one (ConflictsWith or
// ExactlyOneOf, on either side), such as `subnet_id` and `port_id` of a router
// interface or `flavor_id` and `flavor` of a datastore. The provider reports
// both sides once the object exists, and a spec holding both would no longer
// be a valid configuration.
func NoLateInitOfExclusiveArguments() config.ResourceOption {
	return func(r *config.Resource) {
		if r.TerraformResource == nil {
			return
		}
		exclusive := map[string]bool{}
		for name, s := range r.TerraformResource.Schema {
			for _, other := range append(append([]string{}, s.ConflictsWith...), s.ExactlyOneOf...) {
				exclusive[name] = true
				exclusive[other] = true
			}
		}
		ignored := make([]string, 0, len(exclusive))
		for name := range exclusive {
			if s, ok := r.TerraformResource.Schema[name]; ok && s.Optional && s.Computed {
				ignored = append(ignored, name)
			}
		}
		sort.Strings(ignored)
		r.LateInitializer.IgnoredFields = append(r.LateInitializer.IgnoredFields, ignored...)
	}
}
