// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package firewallpolicy


type FirewallPolicyIntrusionDetection struct {
	// In which mode you want to run intrusion detection: `Off`, `Alert` or `Deny`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/firewall_policy#mode FirewallPolicy#mode}
	Mode *string `field:"optional" json:"mode" yaml:"mode"`
	// A list of Private IP address ranges to identify traffic direction.
	//
	// By default, only ranges defined by IANA RFC 1918 are considered private IP addresses.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/firewall_policy#private_ranges FirewallPolicy#private_ranges}
	PrivateRanges *[]*string `field:"optional" json:"privateRanges" yaml:"privateRanges"`
	// signature_overrides block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/firewall_policy#signature_overrides FirewallPolicy#signature_overrides}
	SignatureOverrides interface{} `field:"optional" json:"signatureOverrides" yaml:"signatureOverrides"`
	// traffic_bypass block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/firewall_policy#traffic_bypass FirewallPolicy#traffic_bypass}
	TrafficBypass interface{} `field:"optional" json:"trafficBypass" yaml:"trafficBypass"`
}

