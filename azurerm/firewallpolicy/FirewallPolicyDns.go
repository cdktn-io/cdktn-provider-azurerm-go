// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package firewallpolicy


type FirewallPolicyDns struct {
	// Whether to enable DNS proxy on Firewalls attached to this Firewall Policy.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/firewall_policy#proxy_enabled FirewallPolicy#proxy_enabled}
	ProxyEnabled interface{} `field:"optional" json:"proxyEnabled" yaml:"proxyEnabled"`
	// A list of custom DNS servers' IP addresses.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/firewall_policy#servers FirewallPolicy#servers}
	Servers *[]*string `field:"optional" json:"servers" yaml:"servers"`
}

