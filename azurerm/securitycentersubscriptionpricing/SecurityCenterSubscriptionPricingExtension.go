// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package securitycentersubscriptionpricing


type SecurityCenterSubscriptionPricingExtension struct {
	// The name of extension.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/security_center_subscription_pricing#name SecurityCenterSubscriptionPricing#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// Key/Value pairs that are required for some extensions.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/security_center_subscription_pricing#additional_extension_properties SecurityCenterSubscriptionPricing#additional_extension_properties}
	AdditionalExtensionProperties *map[string]*string `field:"optional" json:"additionalExtensionProperties" yaml:"additionalExtensionProperties"`
}

