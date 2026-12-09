// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package lighthousedefinition


type LighthouseDefinitionEligibleAuthorizationJustInTimeAccessPolicy struct {
	// approver block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lighthouse_definition#approver LighthouseDefinition#approver}
	Approver interface{} `field:"optional" json:"approver" yaml:"approver"`
	// The maximum access duration in ISO 8601 format for just-in-time access requests.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lighthouse_definition#maximum_activation_duration LighthouseDefinition#maximum_activation_duration}
	MaximumActivationDuration *string `field:"optional" json:"maximumActivationDuration" yaml:"maximumActivationDuration"`
	// The multi-factor authorization provider to be used for just-in-time access requests.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lighthouse_definition#multi_factor_auth_provider LighthouseDefinition#multi_factor_auth_provider}
	MultiFactorAuthProvider *string `field:"optional" json:"multiFactorAuthProvider" yaml:"multiFactorAuthProvider"`
}

