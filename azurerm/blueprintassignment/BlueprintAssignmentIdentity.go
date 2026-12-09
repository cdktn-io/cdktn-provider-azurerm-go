// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package blueprintassignment


type BlueprintAssignmentIdentity struct {
	// The type of Managed Service Identity to configure on this resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/blueprint_assignment#type BlueprintAssignment#type}
	Type *string `field:"required" json:"type" yaml:"type"`
	// A set of User Assigned Managed Identity IDs to assign to this resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/blueprint_assignment#identity_ids BlueprintAssignment#identity_ids}
	IdentityIds *[]*string `field:"optional" json:"identityIds" yaml:"identityIds"`
}

