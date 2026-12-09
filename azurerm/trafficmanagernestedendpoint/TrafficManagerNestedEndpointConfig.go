// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package trafficmanagernestedendpoint

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type TrafficManagerNestedEndpointConfig struct {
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
	// The minimum number of endpoints that must be online in the child profile for the parent profile to direct traffic to any of the endpoints in that child profile.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/traffic_manager_nested_endpoint#minimum_child_endpoints TrafficManagerNestedEndpoint#minimum_child_endpoints}
	MinimumChildEndpoints *float64 `field:"required" json:"minimumChildEndpoints" yaml:"minimumChildEndpoints"`
	// The name of the External Endpoint.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/traffic_manager_nested_endpoint#name TrafficManagerNestedEndpoint#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The ID of the Traffic Manager Profile that this External Endpoint should be created within.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/traffic_manager_nested_endpoint#profile_id TrafficManagerNestedEndpoint#profile_id}
	ProfileId *string `field:"required" json:"profileId" yaml:"profileId"`
	// The resource ID of an Azure resource to target.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/traffic_manager_nested_endpoint#target_resource_id TrafficManagerNestedEndpoint#target_resource_id}
	TargetResourceId *string `field:"required" json:"targetResourceId" yaml:"targetResourceId"`
	// custom_header block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/traffic_manager_nested_endpoint#custom_header TrafficManagerNestedEndpoint#custom_header}
	CustomHeader interface{} `field:"optional" json:"customHeader" yaml:"customHeader"`
	// Whether the endpoint is enabled.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/traffic_manager_nested_endpoint#enabled TrafficManagerNestedEndpoint#enabled}
	Enabled interface{} `field:"optional" json:"enabled" yaml:"enabled"`
	// The Azure location of the Endpoint, this must be specified for Profiles using the `Performance` routing method.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/traffic_manager_nested_endpoint#endpoint_location TrafficManagerNestedEndpoint#endpoint_location}
	EndpointLocation *string `field:"optional" json:"endpointLocation" yaml:"endpointLocation"`
	// A list of Geographic Regions used to distribute traffic, such as `WORLD`, `UK` or `DE`.
	//
	// The same location can't be specified in two endpoints. [See the Geographic Hierarchies documentation for more information](https://learn.microsoft.com/rest/api/trafficmanager/geographichierarchies/getdefault).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/traffic_manager_nested_endpoint#geo_mappings TrafficManagerNestedEndpoint#geo_mappings}
	GeoMappings *[]*string `field:"optional" json:"geoMappings" yaml:"geoMappings"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/traffic_manager_nested_endpoint#id TrafficManagerNestedEndpoint#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// The minimum number of IPv4 (DNS record type A) endpoints that must be online in the child profile for the parent profile to direct traffic to any of the endpoints in that child profile.
	//
	// This argument only applies to Endpoints of type `nestedEndpoints`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/traffic_manager_nested_endpoint#minimum_required_child_endpoints_ipv4 TrafficManagerNestedEndpoint#minimum_required_child_endpoints_ipv4}
	MinimumRequiredChildEndpointsIpv4 *float64 `field:"optional" json:"minimumRequiredChildEndpointsIpv4" yaml:"minimumRequiredChildEndpointsIpv4"`
	// The minimum number of IPv6 (DNS record type AAAA) endpoints that must be online in the child profile for the parent profile to direct traffic to any of the endpoints in that child profile.
	//
	// This argument only applies to Endpoints of type `nestedEndpoints`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/traffic_manager_nested_endpoint#minimum_required_child_endpoints_ipv6 TrafficManagerNestedEndpoint#minimum_required_child_endpoints_ipv6}
	MinimumRequiredChildEndpointsIpv6 *float64 `field:"optional" json:"minimumRequiredChildEndpointsIpv6" yaml:"minimumRequiredChildEndpointsIpv6"`
	// The priority of this Endpoint, this must be specified for Profiles using the `Priority` traffic routing method.
	//
	// Supports values between 1 and 1000, with no Endpoints sharing the same value. If omitted the value will be computed in order of creation.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/traffic_manager_nested_endpoint#priority TrafficManagerNestedEndpoint#priority}
	Priority *float64 `field:"optional" json:"priority" yaml:"priority"`
	// subnet block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/traffic_manager_nested_endpoint#subnet TrafficManagerNestedEndpoint#subnet}
	Subnet interface{} `field:"optional" json:"subnet" yaml:"subnet"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/traffic_manager_nested_endpoint#timeouts TrafficManagerNestedEndpoint#timeouts}
	Timeouts *TrafficManagerNestedEndpointTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
	// How much traffic should be distributed to this endpoint, this must be specified for Profiles using the Weighted traffic routing method.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/traffic_manager_nested_endpoint#weight TrafficManagerNestedEndpoint#weight}
	Weight *float64 `field:"optional" json:"weight" yaml:"weight"`
}

