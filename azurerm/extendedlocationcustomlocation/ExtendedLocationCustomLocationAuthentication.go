// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package extendedlocationcustomlocation


type ExtendedLocationCustomLocationAuthentication struct {
	// The value of authentication.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/extended_location_custom_location#value ExtendedLocationCustomLocation#value}
	Value *string `field:"required" json:"value" yaml:"value"`
	// The type of authentication.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/extended_location_custom_location#type ExtendedLocationCustomLocation#type}
	Type *string `field:"optional" json:"type" yaml:"type"`
}

