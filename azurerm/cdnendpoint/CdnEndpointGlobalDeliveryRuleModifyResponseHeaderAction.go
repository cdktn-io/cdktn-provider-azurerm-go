// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package cdnendpoint


type CdnEndpointGlobalDeliveryRuleModifyResponseHeaderAction struct {
	// Action to be executed on a header value.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_endpoint#action CdnEndpoint#action}
	Action *string `field:"required" json:"action" yaml:"action"`
	// The header name.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_endpoint#name CdnEndpoint#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The value of the header. Only needed when `action` is set to `Append` or `overwrite`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_endpoint#value CdnEndpoint#value}
	Value *string `field:"optional" json:"value" yaml:"value"`
}

