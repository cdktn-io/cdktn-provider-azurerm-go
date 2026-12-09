// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package firewallpolicy


type FirewallPolicyInsightsLogAnalyticsWorkspace struct {
	// The Azure Region in which to provision the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/firewall_policy#firewall_location FirewallPolicy#firewall_location}
	FirewallLocation *string `field:"required" json:"firewallLocation" yaml:"firewallLocation"`
	// The ID of the Log Analytics Workspace that the Firewalls associated with this Firewall Policy will send their logs to when their locations match the `firewall_location`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/firewall_policy#id FirewallPolicy#id}
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"required" json:"id" yaml:"id"`
}

