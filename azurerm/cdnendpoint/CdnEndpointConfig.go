// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package cdnendpoint

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type CdnEndpointConfig struct {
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
	// The Azure Region in which to provision the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_endpoint#location CdnEndpoint#location}
	Location *string `field:"required" json:"location" yaml:"location"`
	// The name of the CDN Endpoint.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_endpoint#name CdnEndpoint#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// origin block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_endpoint#origin CdnEndpoint#origin}
	Origin interface{} `field:"required" json:"origin" yaml:"origin"`
	// The CDN Profile to which to attach the CDN Endpoint.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_endpoint#profile_name CdnEndpoint#profile_name}
	ProfileName *string `field:"required" json:"profileName" yaml:"profileName"`
	// The name of the resource group in which to create the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_endpoint#resource_group_name CdnEndpoint#resource_group_name}
	ResourceGroupName *string `field:"required" json:"resourceGroupName" yaml:"resourceGroupName"`
	// An array of strings that indicates a content types on which compression will be applied.
	//
	// The value for the elements should be MIME types.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_endpoint#content_types_to_compress CdnEndpoint#content_types_to_compress}
	ContentTypesToCompress *[]*string `field:"optional" json:"contentTypesToCompress" yaml:"contentTypesToCompress"`
	// delivery_rule block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_endpoint#delivery_rule CdnEndpoint#delivery_rule}
	DeliveryRule interface{} `field:"optional" json:"deliveryRule" yaml:"deliveryRule"`
	// geo_filter block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_endpoint#geo_filter CdnEndpoint#geo_filter}
	GeoFilter interface{} `field:"optional" json:"geoFilter" yaml:"geoFilter"`
	// global_delivery_rule block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_endpoint#global_delivery_rule CdnEndpoint#global_delivery_rule}
	GlobalDeliveryRule *CdnEndpointGlobalDeliveryRule `field:"optional" json:"globalDeliveryRule" yaml:"globalDeliveryRule"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_endpoint#id CdnEndpoint#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// Whether compression is to be enabled.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_endpoint#is_compression_enabled CdnEndpoint#is_compression_enabled}
	IsCompressionEnabled interface{} `field:"optional" json:"isCompressionEnabled" yaml:"isCompressionEnabled"`
	// Whether HTTP allowed.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_endpoint#is_http_allowed CdnEndpoint#is_http_allowed}
	IsHttpAllowed interface{} `field:"optional" json:"isHttpAllowed" yaml:"isHttpAllowed"`
	// Whether HTTPS allowed.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_endpoint#is_https_allowed CdnEndpoint#is_https_allowed}
	IsHttpsAllowed interface{} `field:"optional" json:"isHttpsAllowed" yaml:"isHttpsAllowed"`
	// The type of optimization this CDN Endpoint should optimize for.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_endpoint#optimization_type CdnEndpoint#optimization_type}
	OptimizationType *string `field:"optional" json:"optimizationType" yaml:"optimizationType"`
	// The host header CDN provider will send along with content requests to origins.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_endpoint#origin_host_header CdnEndpoint#origin_host_header}
	OriginHostHeader *string `field:"optional" json:"originHostHeader" yaml:"originHostHeader"`
	// The path used at for origin requests.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_endpoint#origin_path CdnEndpoint#origin_path}
	OriginPath *string `field:"optional" json:"originPath" yaml:"originPath"`
	// The path to a file hosted on the origin which helps accelerate delivery of the dynamic content and calculate the most optimal routes for the CDN.
	//
	// This is relative to the `origin_path`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_endpoint#probe_path CdnEndpoint#probe_path}
	ProbePath *string `field:"optional" json:"probePath" yaml:"probePath"`
	// Sets query string caching behaviour. `NotSet` value can be used for `Premium Verizon` CDN profile.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_endpoint#querystring_caching_behaviour CdnEndpoint#querystring_caching_behaviour}
	QuerystringCachingBehaviour *string `field:"optional" json:"querystringCachingBehaviour" yaml:"querystringCachingBehaviour"`
	// A mapping of tags which should be assigned to the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_endpoint#tags CdnEndpoint#tags}
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_endpoint#timeouts CdnEndpoint#timeouts}
	Timeouts *CdnEndpointTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
}

