// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package kustocluster


type KustoClusterLanguageExtension struct {
	// The language extension image.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kusto_cluster#image KustoCluster#image}
	Image *string `field:"required" json:"image" yaml:"image"`
	// The name of the language extension.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kusto_cluster#name KustoCluster#name}
	Name *string `field:"required" json:"name" yaml:"name"`
}

