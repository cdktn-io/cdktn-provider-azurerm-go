// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package loadtest


type LoadTestEncryption struct {
	// identity block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/load_test#identity LoadTest#identity}
	Identity *LoadTestEncryptionIdentity `field:"required" json:"identity" yaml:"identity"`
	// The URI specifying the Key Vault and key to be used to encrypt data in this resource.
	//
	// The URI should include the key version.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/load_test#key_url LoadTest#key_url}
	KeyUrl *string `field:"required" json:"keyUrl" yaml:"keyUrl"`
}

