// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package subnet


type SubnetServiceEndpoint struct {
	// The name of the Service endpoint to associate with the subnet.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/subnet#service Subnet#service}
	Service *string `field:"required" json:"service" yaml:"service"`
	// The ARM resource ID of the network identifier to associate with the service endpoint.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/subnet#network_identifier Subnet#network_identifier}
	NetworkIdentifier *string `field:"optional" json:"networkIdentifier" yaml:"networkIdentifier"`
}

