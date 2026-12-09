// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package virtualnetworkgateway

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type VirtualNetworkGatewayConfig struct {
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
	// ip_configuration block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_network_gateway#ip_configuration VirtualNetworkGateway#ip_configuration}
	IpConfiguration interface{} `field:"required" json:"ipConfiguration" yaml:"ipConfiguration"`
	// The Azure Region in which to provision the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_network_gateway#location VirtualNetworkGateway#location}
	Location *string `field:"required" json:"location" yaml:"location"`
	// The name of the Virtual Network Gateway.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_network_gateway#name VirtualNetworkGateway#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The name of the resource group in which to create the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_network_gateway#resource_group_name VirtualNetworkGateway#resource_group_name}
	ResourceGroupName *string `field:"required" json:"resourceGroupName" yaml:"resourceGroupName"`
	// Configuration of the size and capacity of the Virtual Network Gateway.
	//
	// A `PolicyBased` gateway only supports the `Basic` SKU. Further, the `UltraPerformance` and `ErGwScale` SKU is only supported by an `ExpressRoute` gateway.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_network_gateway#sku VirtualNetworkGateway#sku}
	Sku *string `field:"required" json:"sku" yaml:"sku"`
	// The type of the Virtual Network Gateway.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_network_gateway#type VirtualNetworkGateway#type}
	Type *string `field:"required" json:"type" yaml:"type"`
	// If `true`, an active-active Virtual Network Gateway will be created.
	//
	// An active-active gateway requires a `HighPerformance` or an `UltraPerformance` SKU. If `false`, an active-standby gateway will be created.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_network_gateway#active_active VirtualNetworkGateway#active_active}
	ActiveActive interface{} `field:"optional" json:"activeActive" yaml:"activeActive"`
	// If `true`, BGP (Border Gateway Protocol) will be enabled for this Virtual Network Gateway.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_network_gateway#bgp_enabled VirtualNetworkGateway#bgp_enabled}
	BgpEnabled interface{} `field:"optional" json:"bgpEnabled" yaml:"bgpEnabled"`
	// Whether BGP Route Translation for NAT is enabled.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_network_gateway#bgp_route_translation_for_nat_enabled VirtualNetworkGateway#bgp_route_translation_for_nat_enabled}
	BgpRouteTranslationForNatEnabled interface{} `field:"optional" json:"bgpRouteTranslationForNatEnabled" yaml:"bgpRouteTranslationForNatEnabled"`
	// bgp_settings block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_network_gateway#bgp_settings VirtualNetworkGateway#bgp_settings}
	BgpSettings *VirtualNetworkGatewayBgpSettings `field:"optional" json:"bgpSettings" yaml:"bgpSettings"`
	// custom_route block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_network_gateway#custom_route VirtualNetworkGateway#custom_route}
	CustomRoute *VirtualNetworkGatewayCustomRoute `field:"optional" json:"customRoute" yaml:"customRoute"`
	// The ID of the Local Network Gateway through which outbound Internet traffic from the Virtual Network in which the gateway is created will be routed (*forced tunnelling*).
	//
	// Refer to the [Azure documentation on forced tunnelling](https://learn.microsoft.com/azure/vpn-gateway/vpn-gateway-forced-tunneling-rm). If not specified, forced tunnelling is disabled.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_network_gateway#default_local_network_gateway_id VirtualNetworkGateway#default_local_network_gateway_id}
	DefaultLocalNetworkGatewayId *string `field:"optional" json:"defaultLocalNetworkGatewayId" yaml:"defaultLocalNetworkGatewayId"`
	// Whether DNS forwarding is enabled.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_network_gateway#dns_forwarding_enabled VirtualNetworkGateway#dns_forwarding_enabled}
	DnsForwardingEnabled interface{} `field:"optional" json:"dnsForwardingEnabled" yaml:"dnsForwardingEnabled"`
	// The Edge Zone within the Azure Region to deploy to.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_network_gateway#edge_zone VirtualNetworkGateway#edge_zone}
	EdgeZone *string `field:"optional" json:"edgeZone" yaml:"edgeZone"`
	// The Generation of the Virtual Network Gateway.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_network_gateway#generation VirtualNetworkGateway#generation}
	Generation *string `field:"optional" json:"generation" yaml:"generation"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_network_gateway#id VirtualNetworkGateway#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// Whether IP Sec Replay Protection is enabled.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_network_gateway#ip_sec_replay_protection_enabled VirtualNetworkGateway#ip_sec_replay_protection_enabled}
	IpSecReplayProtectionEnabled interface{} `field:"optional" json:"ipSecReplayProtectionEnabled" yaml:"ipSecReplayProtectionEnabled"`
	// The maximum scale unit for the Virtual Network Gateway.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_network_gateway#maximum_scale_unit VirtualNetworkGateway#maximum_scale_unit}
	MaximumScaleUnit *float64 `field:"optional" json:"maximumScaleUnit" yaml:"maximumScaleUnit"`
	// The minimum scale unit for the Virtual Network Gateway.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_network_gateway#minimum_scale_unit VirtualNetworkGateway#minimum_scale_unit}
	MinimumScaleUnit *float64 `field:"optional" json:"minimumScaleUnit" yaml:"minimumScaleUnit"`
	// policy_group block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_network_gateway#policy_group VirtualNetworkGateway#policy_group}
	PolicyGroup interface{} `field:"optional" json:"policyGroup" yaml:"policyGroup"`
	// Whether private IP should be enabled on this gateway for connections.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_network_gateway#private_ip_address_enabled VirtualNetworkGateway#private_ip_address_enabled}
	PrivateIpAddressEnabled interface{} `field:"optional" json:"privateIpAddressEnabled" yaml:"privateIpAddressEnabled"`
	// Whether remote VNet traffic that is used to configure this gateway to accept traffic from other Azure Virtual Networks is enabled.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_network_gateway#remote_vnet_traffic_enabled VirtualNetworkGateway#remote_vnet_traffic_enabled}
	RemoteVnetTrafficEnabled interface{} `field:"optional" json:"remoteVnetTrafficEnabled" yaml:"remoteVnetTrafficEnabled"`
	// A mapping of tags which should be assigned to the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_network_gateway#tags VirtualNetworkGateway#tags}
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_network_gateway#timeouts VirtualNetworkGateway#timeouts}
	Timeouts *VirtualNetworkGatewayTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
	// Whether remote VNet traffic that is used to configure this gateway to accept traffic from remote Virtual WAN networks is enabled.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_network_gateway#virtual_wan_traffic_enabled VirtualNetworkGateway#virtual_wan_traffic_enabled}
	VirtualWanTrafficEnabled interface{} `field:"optional" json:"virtualWanTrafficEnabled" yaml:"virtualWanTrafficEnabled"`
	// vpn_client_configuration block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_network_gateway#vpn_client_configuration VirtualNetworkGateway#vpn_client_configuration}
	VpnClientConfiguration *VirtualNetworkGatewayVpnClientConfiguration `field:"optional" json:"vpnClientConfiguration" yaml:"vpnClientConfiguration"`
	// The routing type of the Virtual Network Gateway.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_network_gateway#vpn_type VirtualNetworkGateway#vpn_type}
	VpnType *string `field:"optional" json:"vpnType" yaml:"vpnType"`
}

