// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package iothub


type IothubSku struct {
	// The number of provisioned IoT Hub units.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iothub#capacity Iothub#capacity}
	Capacity *float64 `field:"required" json:"capacity" yaml:"capacity"`
	// The name of the SKU.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iothub#name Iothub#name}
	Name *string `field:"required" json:"name" yaml:"name"`
}

