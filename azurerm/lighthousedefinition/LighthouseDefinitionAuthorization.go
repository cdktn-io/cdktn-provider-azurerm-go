// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package lighthousedefinition


type LighthouseDefinitionAuthorization struct {
	// Principal ID of the security group/Service Principal/user that would be assigned permissions to the projected subscription.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lighthouse_definition#principal_id LighthouseDefinition#principal_id}
	PrincipalId *string `field:"required" json:"principalId" yaml:"principalId"`
	// The Role Definition identifier.
	//
	// This role will define the permissions that are granted to the principal. This cannot be an `Owner` role.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lighthouse_definition#role_definition_id LighthouseDefinition#role_definition_id}
	RoleDefinitionId *string `field:"required" json:"roleDefinitionId" yaml:"roleDefinitionId"`
	// The set of Role Definition IDs which define all the permissions that the principal ID can assign.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lighthouse_definition#delegated_role_definition_ids LighthouseDefinition#delegated_role_definition_ids}
	DelegatedRoleDefinitionIds *[]*string `field:"optional" json:"delegatedRoleDefinitionIds" yaml:"delegatedRoleDefinitionIds"`
	// The display name of the security group/Service Principal/user that would be assigned permissions to the projected subscription.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lighthouse_definition#principal_display_name LighthouseDefinition#principal_display_name}
	PrincipalDisplayName *string `field:"optional" json:"principalDisplayName" yaml:"principalDisplayName"`
}

