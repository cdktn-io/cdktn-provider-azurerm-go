// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package managementgrouppolicyassignment


type ManagementGroupPolicyAssignmentNonComplianceMessage struct {
	// The non-compliance message text.
	//
	// When assigning policy sets (initiatives), unless `policy_definition_reference_id` is specified then this message will be the default for all policies.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/management_group_policy_assignment#content ManagementGroupPolicyAssignment#content}
	Content *string `field:"required" json:"content" yaml:"content"`
	// When assigning policy sets (initiatives), this is the ID of the policy definition that the non-compliance message applies to.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/management_group_policy_assignment#policy_definition_reference_id ManagementGroupPolicyAssignment#policy_definition_reference_id}
	PolicyDefinitionReferenceId *string `field:"optional" json:"policyDefinitionReferenceId" yaml:"policyDefinitionReferenceId"`
}

