// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package webpubsubhub


type WebPubsubHubEventListener struct {
	// The Event Hub name to receive the events.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/web_pubsub_hub#eventhub_name WebPubsubHub#eventhub_name}
	EventhubName *string `field:"required" json:"eventhubName" yaml:"eventhubName"`
	// The Event Hub namespace name to receive the events.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/web_pubsub_hub#eventhub_namespace_name WebPubsubHub#eventhub_namespace_name}
	EventhubNamespaceName *string `field:"required" json:"eventhubNamespaceName" yaml:"eventhubNamespaceName"`
	// The list of system events.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/web_pubsub_hub#system_event_name_filter WebPubsubHub#system_event_name_filter}
	SystemEventNameFilter *[]*string `field:"optional" json:"systemEventNameFilter" yaml:"systemEventNameFilter"`
	// The list of matching user event names. `["*"]` can be used to match all events.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/web_pubsub_hub#user_event_name_filter WebPubsubHub#user_event_name_filter}
	UserEventNameFilter *[]*string `field:"optional" json:"userEventNameFilter" yaml:"userEventNameFilter"`
}

