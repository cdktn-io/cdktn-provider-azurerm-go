// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package resourcepolicyassignment


type ResourcePolicyAssignmentOverridesSelectors struct {
	// A list of policy reference ID values to filter in. Cannot be used with `not_in`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/resource_policy_assignment#in ResourcePolicyAssignment#in}
	In *[]*string `field:"optional" json:"in" yaml:"in"`
	// The characteristic which will narrow down the set of evaluated resources.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/resource_policy_assignment#kind ResourcePolicyAssignment#kind}
	Kind *string `field:"optional" json:"kind" yaml:"kind"`
	// A list of policy reference ID values to filter out. Cannot be used with `in`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/resource_policy_assignment#not_in ResourcePolicyAssignment#not_in}
	NotIn *[]*string `field:"optional" json:"notIn" yaml:"notIn"`
}

