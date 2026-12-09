// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package virtualnetwork


type VirtualNetworkEncryption struct {
	// Whether the encrypted Virtual Network allows VM that does not support encryption.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_network#enforcement VirtualNetwork#enforcement}
	Enforcement *string `field:"required" json:"enforcement" yaml:"enforcement"`
}

