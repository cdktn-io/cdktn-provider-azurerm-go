// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package containerapp


type ContainerAppTemplateCustomScaleRule struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_app#custom_rule_type ContainerApp#custom_rule_type}.
	CustomRuleType *string `field:"required" json:"customRuleType" yaml:"customRuleType"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_app#metadata ContainerApp#metadata}.
	Metadata *map[string]*string `field:"required" json:"metadata" yaml:"metadata"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_app#name ContainerApp#name}.
	Name *string `field:"required" json:"name" yaml:"name"`
	// authentication block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_app#authentication ContainerApp#authentication}
	Authentication interface{} `field:"optional" json:"authentication" yaml:"authentication"`
	// The ID of the identity used to authenticate with the scale rule backend.
	//
	// This can either be the Resource ID of a User Assigned Identity, or `System` for the System Assigned Identity.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_app#identity_id ContainerApp#identity_id}
	IdentityId *string `field:"optional" json:"identityId" yaml:"identityId"`
}

