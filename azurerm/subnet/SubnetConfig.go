// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package subnet

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type SubnetConfig struct {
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
	// The name of the subnet.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/subnet#name Subnet#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The name of the resource group in which to create the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/subnet#resource_group_name Subnet#resource_group_name}
	ResourceGroupName *string `field:"required" json:"resourceGroupName" yaml:"resourceGroupName"`
	// The name of the Virtual Network to which to attach the subnet.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/subnet#virtual_network_name Subnet#virtual_network_name}
	VirtualNetworkName *string `field:"required" json:"virtualNetworkName" yaml:"virtualNetworkName"`
	// The address prefixes to use for the subnet.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/subnet#address_prefixes Subnet#address_prefixes}
	AddressPrefixes *[]*string `field:"optional" json:"addressPrefixes" yaml:"addressPrefixes"`
	// Enable default outbound access to the internet for the subnet.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/subnet#default_outbound_access_enabled Subnet#default_outbound_access_enabled}
	DefaultOutboundAccessEnabled interface{} `field:"optional" json:"defaultOutboundAccessEnabled" yaml:"defaultOutboundAccessEnabled"`
	// delegation block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/subnet#delegation Subnet#delegation}
	Delegation interface{} `field:"optional" json:"delegation" yaml:"delegation"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/subnet#id Subnet#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// ip_address_pool block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/subnet#ip_address_pool Subnet#ip_address_pool}
	IpAddressPool *SubnetIpAddressPool `field:"optional" json:"ipAddressPool" yaml:"ipAddressPool"`
	// The ID of the Network Security Group to associate with the subnet.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/subnet#network_security_group_id_wo Subnet#network_security_group_id_wo}
	NetworkSecurityGroupIdWo *string `field:"optional" json:"networkSecurityGroupIdWo" yaml:"networkSecurityGroupIdWo"`
	// An integer that must be incremented whenever `network_security_group_id_wo` is updated.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/subnet#network_security_group_id_wo_version Subnet#network_security_group_id_wo_version}
	NetworkSecurityGroupIdWoVersion *float64 `field:"optional" json:"networkSecurityGroupIdWoVersion" yaml:"networkSecurityGroupIdWoVersion"`
	// Enable or Disable network policies for the Private Endpoint on the subnet.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/subnet#private_endpoint_network_policies Subnet#private_endpoint_network_policies}
	PrivateEndpointNetworkPolicies *string `field:"optional" json:"privateEndpointNetworkPolicies" yaml:"privateEndpointNetworkPolicies"`
	// Enable or Disable network policies for the Private Link Service on the subnet.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/subnet#private_link_service_network_policies_enabled Subnet#private_link_service_network_policies_enabled}
	PrivateLinkServiceNetworkPoliciesEnabled interface{} `field:"optional" json:"privateLinkServiceNetworkPoliciesEnabled" yaml:"privateLinkServiceNetworkPoliciesEnabled"`
	// The ID of the Route Table to associate with the subnet.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/subnet#route_table_id_wo Subnet#route_table_id_wo}
	RouteTableIdWo *string `field:"optional" json:"routeTableIdWo" yaml:"routeTableIdWo"`
	// An integer that must be incremented whenever `route_table_id_wo` is updated.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/subnet#route_table_id_wo_version Subnet#route_table_id_wo_version}
	RouteTableIdWoVersion *float64 `field:"optional" json:"routeTableIdWoVersion" yaml:"routeTableIdWoVersion"`
	// service_endpoint block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/subnet#service_endpoint Subnet#service_endpoint}
	ServiceEndpoint interface{} `field:"optional" json:"serviceEndpoint" yaml:"serviceEndpoint"`
	// The list of IDs of Service Endpoint Policies to associate with the subnet.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/subnet#service_endpoint_policy_ids Subnet#service_endpoint_policy_ids}
	ServiceEndpointPolicyIds *[]*string `field:"optional" json:"serviceEndpointPolicyIds" yaml:"serviceEndpointPolicyIds"`
	// The sharing scope of the subnet.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/subnet#sharing_scope Subnet#sharing_scope}
	SharingScope *string `field:"optional" json:"sharingScope" yaml:"sharingScope"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/subnet#timeouts Subnet#timeouts}
	Timeouts *SubnetTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
}

