// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package lighthousedefinition


type LighthouseDefinitionEligibleAuthorization struct {
	// Principal ID of the security group/Service Principal/user that would be assigned permissions to the projected subscription.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lighthouse_definition#principal_id LighthouseDefinition#principal_id}
	PrincipalId *string `field:"required" json:"principalId" yaml:"principalId"`
	// The Principal ID of the Azure built-in role that defines the permissions that the Azure Active Directory will have on the projected scope.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lighthouse_definition#role_definition_id LighthouseDefinition#role_definition_id}
	RoleDefinitionId *string `field:"required" json:"roleDefinitionId" yaml:"roleDefinitionId"`
	// just_in_time_access_policy block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lighthouse_definition#just_in_time_access_policy LighthouseDefinition#just_in_time_access_policy}
	JustInTimeAccessPolicy *LighthouseDefinitionEligibleAuthorizationJustInTimeAccessPolicy `field:"optional" json:"justInTimeAccessPolicy" yaml:"justInTimeAccessPolicy"`
	// The display name of the Azure Active Directory Principal.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lighthouse_definition#principal_display_name LighthouseDefinition#principal_display_name}
	PrincipalDisplayName *string `field:"optional" json:"principalDisplayName" yaml:"principalDisplayName"`
}

