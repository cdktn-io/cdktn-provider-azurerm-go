// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package fabriccapacity


type FabricCapacitySku struct {
	// The name of the SKU to use for the Fabric Capacity.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/fabric_capacity#name FabricCapacity#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The tier of the SKU to use for the Fabric Capacity.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/fabric_capacity#tier FabricCapacity#tier}
	Tier *string `field:"required" json:"tier" yaml:"tier"`
}

