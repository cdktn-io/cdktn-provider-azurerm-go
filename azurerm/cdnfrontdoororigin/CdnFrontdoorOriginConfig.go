// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package cdnfrontdoororigin

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type CdnFrontdoorOriginConfig struct {
	// Experimental.
	Connection interface{} `field:"optional" json:"connection" yaml:"connection"`
	// Experimental.
	Count interface{} `field:"optional" json:"count" yaml:"count"`
	// Experimental.
	DependsOn *[]cdktn.ITerraformDependable `field:"optional" json:"dependsOn" yaml:"dependsOn"`
	// Experimental.
	ForEach cdktn.ITerraformIterator `field:"optional" json:"forEach" yaml:"forEach"`
	// Experimental.
	Lifecycle *cdktn.TerraformResourceLifecycle `field:"optional" json:"lifecycle" yaml:"lifecycle"`
	// Experimental.
	Provider cdktn.TerraformProvider `field:"optional" json:"provider" yaml:"provider"`
	// Experimental.
	Provisioners *[]interface{} `field:"optional" json:"provisioners" yaml:"provisioners"`
	// The ID of the Front Door Origin Group within which this Front Door Origin should exist.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_frontdoor_origin#cdn_frontdoor_origin_group_id CdnFrontdoorOrigin#cdn_frontdoor_origin_group_id}
	CdnFrontdoorOriginGroupId *string `field:"required" json:"cdnFrontdoorOriginGroupId" yaml:"cdnFrontdoorOriginGroupId"`
	// Whether certificate name checks are enabled for this origin.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_frontdoor_origin#certificate_name_check_enabled CdnFrontdoorOrigin#certificate_name_check_enabled}
	CertificateNameCheckEnabled interface{} `field:"required" json:"certificateNameCheckEnabled" yaml:"certificateNameCheckEnabled"`
	// The IPv4 address, IPv6 address or Domain name of the Origin.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_frontdoor_origin#host_name CdnFrontdoorOrigin#host_name}
	HostName *string `field:"required" json:"hostName" yaml:"hostName"`
	// The name which should be used for this Front Door Origin.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_frontdoor_origin#name CdnFrontdoorOrigin#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// Whether the origin should be enabled.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_frontdoor_origin#enabled CdnFrontdoorOrigin#enabled}
	Enabled interface{} `field:"optional" json:"enabled" yaml:"enabled"`
	// The value of the HTTP port.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_frontdoor_origin#http_port CdnFrontdoorOrigin#http_port}
	HttpPort *float64 `field:"optional" json:"httpPort" yaml:"httpPort"`
	// The value of the HTTPS port.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_frontdoor_origin#https_port CdnFrontdoorOrigin#https_port}
	HttpsPort *float64 `field:"optional" json:"httpsPort" yaml:"httpsPort"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_frontdoor_origin#id CdnFrontdoorOrigin#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// The host header value (an IPv4 address, IPv6 address or Domain name) which is sent to the origin with each request.
	//
	// If unspecified the hostname from the request will be used.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_frontdoor_origin#origin_host_header CdnFrontdoorOrigin#origin_host_header}
	OriginHostHeader *string `field:"optional" json:"originHostHeader" yaml:"originHostHeader"`
	// Priority of origin in given origin group for load balancing.
	//
	// Higher priorities will not be used for load balancing if any lower priority origin is healthy.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_frontdoor_origin#priority CdnFrontdoorOrigin#priority}
	Priority *float64 `field:"optional" json:"priority" yaml:"priority"`
	// private_link block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_frontdoor_origin#private_link CdnFrontdoorOrigin#private_link}
	PrivateLink *CdnFrontdoorOriginPrivateLink `field:"optional" json:"privateLink" yaml:"privateLink"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_frontdoor_origin#timeouts CdnFrontdoorOrigin#timeouts}
	Timeouts *CdnFrontdoorOriginTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
	// The weight of the origin in a given origin group for load balancing.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_frontdoor_origin#weight CdnFrontdoorOrigin#weight}
	Weight *float64 `field:"optional" json:"weight" yaml:"weight"`
}

