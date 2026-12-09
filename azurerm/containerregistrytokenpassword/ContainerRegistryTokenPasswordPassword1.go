// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package containerregistrytokenpassword


type ContainerRegistryTokenPasswordPassword1 struct {
	// The expiration date of the password in RFC3339 format. If not specified, the password never expires.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry_token_password#expiry ContainerRegistryTokenPassword#expiry}
	Expiry *string `field:"optional" json:"expiry" yaml:"expiry"`
}

