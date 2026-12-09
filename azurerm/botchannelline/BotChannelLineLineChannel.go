// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package botchannelline


type BotChannelLineLineChannel struct {
	// The access token which is used to call the Line Channel API.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/bot_channel_line#access_token BotChannelLine#access_token}
	AccessToken *string `field:"required" json:"accessToken" yaml:"accessToken"`
	// The secret which is used to access the Line Channel.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/bot_channel_line#secret BotChannelLine#secret}
	Secret *string `field:"required" json:"secret" yaml:"secret"`
}

