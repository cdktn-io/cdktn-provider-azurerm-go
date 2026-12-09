// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package managementgrouppolicyassignment


type ManagementGroupPolicyAssignmentResourceSelectorsSelectors struct {
	// The characteristic which will narrow down the set of evaluated resources.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/management_group_policy_assignment#kind ManagementGroupPolicyAssignment#kind}
	Kind *string `field:"required" json:"kind" yaml:"kind"`
	// A list of allowed values for the specified kind.
	//
	// Cannot be used with `not_in`. Can contain up to 50 values.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/management_group_policy_assignment#in ManagementGroupPolicyAssignment#in}
	In *[]*string `field:"optional" json:"in" yaml:"in"`
	// A list of not-allowed values for the specified kind.
	//
	// Cannot be used with `in`. Can contain up to 50 values.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/management_group_policy_assignment#not_in ManagementGroupPolicyAssignment#not_in}
	NotIn *[]*string `field:"optional" json:"notIn" yaml:"notIn"`
}

