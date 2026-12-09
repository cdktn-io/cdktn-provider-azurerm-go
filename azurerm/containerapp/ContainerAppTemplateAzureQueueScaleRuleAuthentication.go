// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package containerapp


type ContainerAppTemplateAzureQueueScaleRuleAuthentication struct {
	// The name of the Container App Secret to use for this Scale Rule Authentication.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_app#secret_name ContainerApp#secret_name}
	SecretName *string `field:"required" json:"secretName" yaml:"secretName"`
	// The Trigger Parameter name to use to supply the value retrieved from the `secret_name`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_app#trigger_parameter ContainerApp#trigger_parameter}
	TriggerParameter *string `field:"required" json:"triggerParameter" yaml:"triggerParameter"`
}

