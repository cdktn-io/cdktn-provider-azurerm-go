// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package vpnserverconfigurationpolicygroup


type VpnServerConfigurationPolicyGroupPolicy struct {
	// The name of the VPN Server Configuration Policy member.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/vpn_server_configuration_policy_group#name VpnServerConfigurationPolicyGroup#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The attribute type of the VPN Server Configuration Policy member.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/vpn_server_configuration_policy_group#type VpnServerConfigurationPolicyGroup#type}
	Type *string `field:"required" json:"type" yaml:"type"`
	// The value of the attribute that is used for the VPN Server Configuration Policy member.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/vpn_server_configuration_policy_group#value VpnServerConfigurationPolicyGroup#value}
	Value *string `field:"required" json:"value" yaml:"value"`
}

