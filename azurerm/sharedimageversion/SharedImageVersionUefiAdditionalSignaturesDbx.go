// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package sharedimageversion


type SharedImageVersionUefiAdditionalSignaturesDbx struct {
	// The type of key signature.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/shared_image_version#type SharedImageVersion#type}
	Type *string `field:"required" json:"type" yaml:"type"`
	// A list of Base64-encoded values for this key.
	//
	// For `x509` keys this is the DER-encoded certificate, for `sha256` keys this is the hash.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/shared_image_version#values_base64 SharedImageVersion#values_base64}
	ValuesBase64 *[]*string `field:"required" json:"valuesBase64" yaml:"valuesBase64"`
}

