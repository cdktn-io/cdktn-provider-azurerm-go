// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package webpubsubhub


type WebPubsubHubEventHandler struct {
	// The Event Handler URL Template.
	//
	// Two predefined parameters `{hub}` and `{event}` are available to use in the template. The value of the EventHandler URL is dynamically calculated when the client request comes in. Example: `http://example.com/api/{hub}/{event}`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/web_pubsub_hub#url_template WebPubsubHub#url_template}
	UrlTemplate *string `field:"required" json:"urlTemplate" yaml:"urlTemplate"`
	// auth block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/web_pubsub_hub#auth WebPubsubHub#auth}
	Auth *WebPubsubHubEventHandlerAuth `field:"optional" json:"auth" yaml:"auth"`
	// The list of system events.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/web_pubsub_hub#system_events WebPubsubHub#system_events}
	SystemEvents *[]*string `field:"optional" json:"systemEvents" yaml:"systemEvents"`
	// The matching event names.
	//
	// There are 3 kinds of patterns supported: * `*` matches any event name * `,` Combine multiple events with `,` for example `event1,event2`, it matches event `event1` and `event2` * The single event name, for example `event1`, it matches `event1`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/web_pubsub_hub#user_event_pattern WebPubsubHub#user_event_pattern}
	UserEventPattern *string `field:"optional" json:"userEventPattern" yaml:"userEventPattern"`
}

