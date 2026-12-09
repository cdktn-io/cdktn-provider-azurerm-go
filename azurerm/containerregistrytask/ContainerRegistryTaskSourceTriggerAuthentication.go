// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package containerregistrytask


type ContainerRegistryTaskSourceTriggerAuthentication struct {
	// The access token used to access the source control provider.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry_task#token ContainerRegistryTask#token}
	Token *string `field:"required" json:"token" yaml:"token"`
	// The type of the token.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry_task#token_type ContainerRegistryTask#token_type}
	TokenType *string `field:"required" json:"tokenType" yaml:"tokenType"`
	// Time in seconds that the token remains valid.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry_task#expire_in_seconds ContainerRegistryTask#expire_in_seconds}
	ExpireInSeconds *float64 `field:"optional" json:"expireInSeconds" yaml:"expireInSeconds"`
	// The refresh token used to refresh the access token.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry_task#refresh_token ContainerRegistryTask#refresh_token}
	RefreshToken *string `field:"optional" json:"refreshToken" yaml:"refreshToken"`
	// The scope of the access token.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry_task#scope ContainerRegistryTask#scope}
	Scope *string `field:"optional" json:"scope" yaml:"scope"`
}

