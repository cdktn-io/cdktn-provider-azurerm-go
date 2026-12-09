// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package networkmanager


type NetworkManagerScope struct {
	// A list of Management Group IDs.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/network_manager#management_group_ids NetworkManager#management_group_ids}
	ManagementGroupIds *[]*string `field:"optional" json:"managementGroupIds" yaml:"managementGroupIds"`
	// A list of subscription IDs.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/network_manager#subscription_ids NetworkManager#subscription_ids}
	SubscriptionIds *[]*string `field:"optional" json:"subscriptionIds" yaml:"subscriptionIds"`
}

