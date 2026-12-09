// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package botchannelwebchat


type BotChannelWebChatSite struct {
	// The name of the site.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/bot_channel_web_chat#name BotChannelWebChat#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// Whether the endpoint parameters are enabled for this site.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/bot_channel_web_chat#endpoint_parameters_enabled BotChannelWebChat#endpoint_parameters_enabled}
	EndpointParametersEnabled interface{} `field:"optional" json:"endpointParametersEnabled" yaml:"endpointParametersEnabled"`
	// Whether the storage site is enabled for detailed logging.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/bot_channel_web_chat#storage_enabled BotChannelWebChat#storage_enabled}
	StorageEnabled interface{} `field:"optional" json:"storageEnabled" yaml:"storageEnabled"`
	// Whether the user upload is enabled for this site.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/bot_channel_web_chat#user_upload_enabled BotChannelWebChat#user_upload_enabled}
	UserUploadEnabled interface{} `field:"optional" json:"userUploadEnabled" yaml:"userUploadEnabled"`
}

