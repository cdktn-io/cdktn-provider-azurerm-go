// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package customprovider


type CustomProviderAction struct {
	// The endpoint of the action.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/custom_provider#endpoint CustomProvider#endpoint}
	Endpoint *string `field:"required" json:"endpoint" yaml:"endpoint"`
	// The name of the action.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/custom_provider#name CustomProvider#name}
	Name *string `field:"required" json:"name" yaml:"name"`
}

