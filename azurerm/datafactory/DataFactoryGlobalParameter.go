// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datafactory


type DataFactoryGlobalParameter struct {
	// The global parameter name.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/data_factory#name DataFactory#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The global parameter type.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/data_factory#type DataFactory#type}
	Type *string `field:"required" json:"type" yaml:"type"`
	// The global parameter value.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/data_factory#value DataFactory#value}
	Value *string `field:"required" json:"value" yaml:"value"`
}

