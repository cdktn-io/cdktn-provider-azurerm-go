// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package eventgridnamespace


type EventgridNamespaceTopicSpacesConfigurationDynamicRoutingEnrichment struct {
	// The enrichment key.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/eventgrid_namespace#key EventgridNamespace#key}
	Key *string `field:"required" json:"key" yaml:"key"`
	// The enrichment value.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/eventgrid_namespace#value EventgridNamespace#value}
	Value *string `field:"required" json:"value" yaml:"value"`
}

