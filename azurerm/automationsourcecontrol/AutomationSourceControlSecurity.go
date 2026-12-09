// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package automationsourcecontrol


type AutomationSourceControlSecurity struct {
	// The access token of specified repo.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/automation_source_control#token AutomationSourceControl#token}
	Token *string `field:"required" json:"token" yaml:"token"`
	// The token type.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/automation_source_control#token_type AutomationSourceControl#token_type}
	TokenType *string `field:"required" json:"tokenType" yaml:"tokenType"`
	// The refresh token of specified repository.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/automation_source_control#refresh_token AutomationSourceControl#refresh_token}
	RefreshToken *string `field:"optional" json:"refreshToken" yaml:"refreshToken"`
}

