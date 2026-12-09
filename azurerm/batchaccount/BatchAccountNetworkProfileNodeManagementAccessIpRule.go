// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package batchaccount


type BatchAccountNetworkProfileNodeManagementAccessIpRule struct {
	// The CIDR block from which requests will match the rule.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_account#ip_range BatchAccount#ip_range}
	IpRange *string `field:"required" json:"ipRange" yaml:"ipRange"`
	// The action of the IP rule.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_account#action BatchAccount#action}
	Action *string `field:"optional" json:"action" yaml:"action"`
}

