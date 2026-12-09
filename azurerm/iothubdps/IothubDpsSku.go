// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package iothubdps


type IothubDpsSku struct {
	// The number of provisioned IoT Device Provisioning Service units.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iothub_dps#capacity IothubDps#capacity}
	Capacity *float64 `field:"required" json:"capacity" yaml:"capacity"`
	// The name of the SKU. Currently can only be set to `S1`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iothub_dps#name IothubDps#name}
	Name *string `field:"required" json:"name" yaml:"name"`
}

