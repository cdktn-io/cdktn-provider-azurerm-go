// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package botchanneldirectline


type BotChannelDirectlineSite struct {
	// The name of the site.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/bot_channel_directline#name BotChannelDirectline#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// Enables/Disables this site.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/bot_channel_directline#enabled BotChannelDirectline#enabled}
	Enabled interface{} `field:"optional" json:"enabled" yaml:"enabled"`
	// Whether the endpoint parameters are enabled for this site.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/bot_channel_directline#endpoint_parameters_enabled BotChannelDirectline#endpoint_parameters_enabled}
	EndpointParametersEnabled interface{} `field:"optional" json:"endpointParametersEnabled" yaml:"endpointParametersEnabled"`
	// Enables additional security measures for this site, see [Direct Line enhanced authentication](https://learn.microsoft.com/azure/bot-service/bot-builder-security-enhanced?view=azure-bot-service-4.0). Disabled by default.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/bot_channel_directline#enhanced_authentication_enabled BotChannelDirectline#enhanced_authentication_enabled}
	EnhancedAuthenticationEnabled interface{} `field:"optional" json:"enhancedAuthenticationEnabled" yaml:"enhancedAuthenticationEnabled"`
	// Whether the storage site is enabled for detailed logging.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/bot_channel_directline#storage_enabled BotChannelDirectline#storage_enabled}
	StorageEnabled interface{} `field:"optional" json:"storageEnabled" yaml:"storageEnabled"`
	// This field is required when `enhanced_authentication_enabled` is enabled. Determines which origins can establish a Directline conversation for this site.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/bot_channel_directline#trusted_origins BotChannelDirectline#trusted_origins}
	TrustedOrigins *[]*string `field:"optional" json:"trustedOrigins" yaml:"trustedOrigins"`
	// Whether the user upload is enabled for this site.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/bot_channel_directline#user_upload_enabled BotChannelDirectline#user_upload_enabled}
	UserUploadEnabled interface{} `field:"optional" json:"userUploadEnabled" yaml:"userUploadEnabled"`
	// Enables v1 of the Directline protocol for this site.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/bot_channel_directline#v1_allowed BotChannelDirectline#v1_allowed}
	V1Allowed interface{} `field:"optional" json:"v1Allowed" yaml:"v1Allowed"`
	// Enables v3 of the Directline protocol for this site.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/bot_channel_directline#v3_allowed BotChannelDirectline#v3_allowed}
	V3Allowed interface{} `field:"optional" json:"v3Allowed" yaml:"v3Allowed"`
}

