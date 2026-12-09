// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package resourceproviderregistration


type ResourceProviderRegistrationFeature struct {
	// The name of the feature to register.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/resource_provider_registration#name ResourceProviderRegistration#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// Whether this feature should be Registered or Unregistered.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/resource_provider_registration#registered ResourceProviderRegistration#registered}
	Registered interface{} `field:"required" json:"registered" yaml:"registered"`
}

