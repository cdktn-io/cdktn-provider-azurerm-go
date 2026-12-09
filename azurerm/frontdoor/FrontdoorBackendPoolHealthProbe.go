// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package frontdoor


type FrontdoorBackendPoolHealthProbe struct {
	// The name of the Health Probe.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/frontdoor#name Frontdoor#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// Whether this health probe is enabled.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/frontdoor#enabled Frontdoor#enabled}
	Enabled interface{} `field:"optional" json:"enabled" yaml:"enabled"`
	// The number of seconds between each Health Probe.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/frontdoor#interval_in_seconds Frontdoor#interval_in_seconds}
	IntervalInSeconds *float64 `field:"optional" json:"intervalInSeconds" yaml:"intervalInSeconds"`
	// The path to use for the Health Probe.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/frontdoor#path Frontdoor#path}
	Path *string `field:"optional" json:"path" yaml:"path"`
	// The HTTP method the health probe uses when querying the backend pool instances.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/frontdoor#probe_method Frontdoor#probe_method}
	ProbeMethod *string `field:"optional" json:"probeMethod" yaml:"probeMethod"`
	// Protocol scheme to use for the Health Probe.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/frontdoor#protocol Frontdoor#protocol}
	Protocol *string `field:"optional" json:"protocol" yaml:"protocol"`
}

