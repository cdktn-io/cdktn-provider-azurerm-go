// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package policysetdefinition


type PolicySetDefinitionPolicyDefinitionGroup struct {
	// The name which should be used for this Policy Definition Group.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/policy_set_definition#name PolicySetDefinition#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The ID of a resource that contains additional metadata for this Policy Definition Group.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/policy_set_definition#additional_metadata_resource_id PolicySetDefinition#additional_metadata_resource_id}
	AdditionalMetadataResourceId *string `field:"optional" json:"additionalMetadataResourceId" yaml:"additionalMetadataResourceId"`
	// The category of this Policy Definition Group.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/policy_set_definition#category PolicySetDefinition#category}
	Category *string `field:"optional" json:"category" yaml:"category"`
	// The description of this Policy Definition Group.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/policy_set_definition#description PolicySetDefinition#description}
	Description *string `field:"optional" json:"description" yaml:"description"`
	// The display name of this Policy Definition Group.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/policy_set_definition#display_name PolicySetDefinition#display_name}
	DisplayName *string `field:"optional" json:"displayName" yaml:"displayName"`
}

