// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package networkmanageradminrule


type NetworkManagerAdminRuleDestination struct {
	// The address prefix.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/network_manager_admin_rule#address_prefix NetworkManagerAdminRule#address_prefix}
	AddressPrefix *string `field:"required" json:"addressPrefix" yaml:"addressPrefix"`
	// The address prefix type. For more information, see [this document](https://learn.microsoft.com/azure/virtual-network-manager/concept-security-admins#source-and-destination-types).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/network_manager_admin_rule#address_prefix_type NetworkManagerAdminRule#address_prefix_type}
	AddressPrefixType *string `field:"required" json:"addressPrefixType" yaml:"addressPrefixType"`
}

