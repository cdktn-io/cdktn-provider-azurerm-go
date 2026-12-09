// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package firewall


type FirewallVirtualHub struct {
	// The ID of the Virtual Hub where the Firewall resides in.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/firewall#virtual_hub_id Firewall#virtual_hub_id}
	VirtualHubId *string `field:"required" json:"virtualHubId" yaml:"virtualHubId"`
	// The number of public IPs to assign to the Firewall.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/firewall#public_ip_count Firewall#public_ip_count}
	PublicIpCount *float64 `field:"optional" json:"publicIpCount" yaml:"publicIpCount"`
}

