// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package cognitivedeployment


type CognitiveDeploymentSku struct {
	// The name of the SKU.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cognitive_deployment#name CognitiveDeployment#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// Tokens-per-Minute (TPM).
	//
	// The unit of measure for this field is in the thousands of Tokens-per-Minute. If the resources SKU supports scale in/out then the capacity field should be included in the resources' configuration. If the scale in/out is not supported by the resources SKU then this field can be safely omitted. For more information about TPM see the [product documentation](https://learn.microsoft.com/azure/ai-services/openai/how-to/quota?tabs=rest).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cognitive_deployment#capacity CognitiveDeployment#capacity}
	Capacity *float64 `field:"optional" json:"capacity" yaml:"capacity"`
	// If the service has different generations of hardware, for the same SKU, then that can be captured here.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cognitive_deployment#family CognitiveDeployment#family}
	Family *string `field:"optional" json:"family" yaml:"family"`
	// The SKU size.
	//
	// When the name field is the combination of tier and some other value, this would be the standalone code.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cognitive_deployment#size CognitiveDeployment#size}
	Size *string `field:"optional" json:"size" yaml:"size"`
	// This property is required only when multiple tiers are available with the SKU name.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cognitive_deployment#tier CognitiveDeployment#tier}
	Tier *string `field:"optional" json:"tier" yaml:"tier"`
}

