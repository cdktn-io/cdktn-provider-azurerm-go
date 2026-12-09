// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package lighthousedefinition


type LighthouseDefinitionPlan struct {
	// The plan name of the marketplace offer.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lighthouse_definition#name LighthouseDefinition#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The product code of the plan.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lighthouse_definition#product LighthouseDefinition#product}
	Product *string `field:"required" json:"product" yaml:"product"`
	// The publisher ID of the plan.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lighthouse_definition#publisher LighthouseDefinition#publisher}
	Publisher *string `field:"required" json:"publisher" yaml:"publisher"`
	// The version of the plan.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lighthouse_definition#version LighthouseDefinition#version}
	Version *string `field:"required" json:"version" yaml:"version"`
}

