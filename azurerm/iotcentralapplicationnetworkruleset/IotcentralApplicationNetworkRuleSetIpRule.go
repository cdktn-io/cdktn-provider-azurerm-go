// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package iotcentralapplicationnetworkruleset


type IotcentralApplicationNetworkRuleSetIpRule struct {
	// The IP address range in CIDR notation for the IP Rule.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iotcentral_application_network_rule_set#ip_mask IotcentralApplicationNetworkRuleSet#ip_mask}
	IpMask *string `field:"required" json:"ipMask" yaml:"ipMask"`
	// The name of the IP Rule.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iotcentral_application_network_rule_set#name IotcentralApplicationNetworkRuleSet#name}
	Name *string `field:"required" json:"name" yaml:"name"`
}

