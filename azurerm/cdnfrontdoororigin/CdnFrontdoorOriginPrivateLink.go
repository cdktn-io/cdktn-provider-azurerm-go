// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package cdnfrontdoororigin


type CdnFrontdoorOriginPrivateLink struct {
	// The Azure Region in which to provision the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_frontdoor_origin#location CdnFrontdoorOrigin#location}
	Location *string `field:"required" json:"location" yaml:"location"`
	// The ID of the Azure Resource to connect to via the Private Link.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_frontdoor_origin#private_link_target_id CdnFrontdoorOrigin#private_link_target_id}
	PrivateLinkTargetId *string `field:"required" json:"privateLinkTargetId" yaml:"privateLinkTargetId"`
	// The request message that will be submitted to the `private_link_target_id` when requesting the Private Link endpoint connection.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_frontdoor_origin#request_message CdnFrontdoorOrigin#request_message}
	RequestMessage *string `field:"optional" json:"requestMessage" yaml:"requestMessage"`
	// The type of target for this Private Link Endpoint.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_frontdoor_origin#target_type CdnFrontdoorOrigin#target_type}
	TargetType *string `field:"optional" json:"targetType" yaml:"targetType"`
}

