// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package webpubsubsocketio


type WebPubsubSocketioSku struct {
	// The SKU to use for this Web PubSub Service.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/web_pubsub_socketio#name WebPubsubSocketio#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The number of units associated with this Web PubSub Service.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/web_pubsub_socketio#capacity WebPubsubSocketio#capacity}
	Capacity *float64 `field:"optional" json:"capacity" yaml:"capacity"`
}

