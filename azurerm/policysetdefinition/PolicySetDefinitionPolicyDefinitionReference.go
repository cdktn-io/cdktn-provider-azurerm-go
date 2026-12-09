// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package policysetdefinition


type PolicySetDefinitionPolicyDefinitionReference struct {
	// The ID of the Policy Definition to include in this Policy Set Definition.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/policy_set_definition#policy_definition_id PolicySetDefinition#policy_definition_id}
	PolicyDefinitionId *string `field:"required" json:"policyDefinitionId" yaml:"policyDefinitionId"`
	// Parameter values for the references Policy Definition in JSON format.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/policy_set_definition#parameter_values PolicySetDefinition#parameter_values}
	ParameterValues *string `field:"optional" json:"parameterValues" yaml:"parameterValues"`
	// A list of Policy Definition Groups names that this Policy Definition Reference belongs to.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/policy_set_definition#policy_group_names PolicySetDefinition#policy_group_names}
	PolicyGroupNames *[]*string `field:"optional" json:"policyGroupNames" yaml:"policyGroupNames"`
	// A unique ID within this Policy Set Definition for this Policy Definition Reference.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/policy_set_definition#reference_id PolicySetDefinition#reference_id}
	ReferenceId *string `field:"optional" json:"referenceId" yaml:"referenceId"`
	// The version of the Policy Definition to use.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/policy_set_definition#version PolicySetDefinition#version}
	Version *string `field:"optional" json:"version" yaml:"version"`
}

