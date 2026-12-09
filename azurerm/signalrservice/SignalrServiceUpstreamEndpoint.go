// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package signalrservice


type SignalrServiceUpstreamEndpoint struct {
	// The categories to match on, or `*` for all.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/signalr_service#category_pattern SignalrService#category_pattern}
	CategoryPattern *[]*string `field:"required" json:"categoryPattern" yaml:"categoryPattern"`
	// The events to match on, or `*` for all.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/signalr_service#event_pattern SignalrService#event_pattern}
	EventPattern *[]*string `field:"required" json:"eventPattern" yaml:"eventPattern"`
	// The hubs to match on, or `*` for all.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/signalr_service#hub_pattern SignalrService#hub_pattern}
	HubPattern *[]*string `field:"required" json:"hubPattern" yaml:"hubPattern"`
	// The upstream URL Template. This can be a URL or a template such as `http://host.com/{hub}/api/{category}/{event}`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/signalr_service#url_template SignalrService#url_template}
	UrlTemplate *string `field:"required" json:"urlTemplate" yaml:"urlTemplate"`
	// The Managed Identity IDs to be assigned to this signalR upstream setting by using resource UUID as both system assigned and User Assigned Identity is supported.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/signalr_service#user_assigned_identity_id SignalrService#user_assigned_identity_id}
	UserAssignedIdentityId *string `field:"optional" json:"userAssignedIdentityId" yaml:"userAssignedIdentityId"`
}

