// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package signalrservice


type SignalrServiceSku struct {
	// The number of units associated with this SignalR service.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/signalr_service#capacity SignalrService#capacity}
	Capacity *float64 `field:"required" json:"capacity" yaml:"capacity"`
	// Which tier to use.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/signalr_service#name SignalrService#name}
	Name *string `field:"required" json:"name" yaml:"name"`
}

