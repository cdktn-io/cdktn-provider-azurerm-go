// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package eventgridsystemtopiceventsubscription


type EventgridSystemTopicEventSubscriptionDeliveryProperty struct {
	// The name of the header to forward to the destination.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/eventgrid_system_topic_event_subscription#header_name EventgridSystemTopicEventSubscription#header_name}
	HeaderName *string `field:"required" json:"headerName" yaml:"headerName"`
	// The type of header value.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/eventgrid_system_topic_event_subscription#type EventgridSystemTopicEventSubscription#type}
	Type *string `field:"required" json:"type" yaml:"type"`
	// Whether the value is secret and should be protected.
	//
	// When `true`, this value won't be returned via Azure API requests.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/eventgrid_system_topic_event_subscription#secret EventgridSystemTopicEventSubscription#secret}
	Secret interface{} `field:"optional" json:"secret" yaml:"secret"`
	// If the `type` is `Dynamic`, then provide the payload field to be used as the value.
	//
	// Valid source fields differ by subscription type.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/eventgrid_system_topic_event_subscription#source_field EventgridSystemTopicEventSubscription#source_field}
	SourceField *string `field:"optional" json:"sourceField" yaml:"sourceField"`
	// The header value. Must be provided when the `type` is `Static`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/eventgrid_system_topic_event_subscription#value EventgridSystemTopicEventSubscription#value}
	Value *string `field:"optional" json:"value" yaml:"value"`
}

