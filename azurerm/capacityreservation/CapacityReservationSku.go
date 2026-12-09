// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package capacityreservation


type CapacityReservationSku struct {
	// The number of instances to be reserved.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/capacity_reservation#capacity CapacityReservation#capacity}
	Capacity *float64 `field:"required" json:"capacity" yaml:"capacity"`
	// Name of the SKU, such as `Standard_F2`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/capacity_reservation#name CapacityReservation#name}
	Name *string `field:"required" json:"name" yaml:"name"`
}

