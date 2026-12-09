// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package expressroutecircuitpeering

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type ExpressRouteCircuitPeeringConfig struct {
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
	// The name of the ExpressRoute Circuit in which to create the Peering.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/express_route_circuit_peering#express_route_circuit_name ExpressRouteCircuitPeering#express_route_circuit_name}
	ExpressRouteCircuitName *string `field:"required" json:"expressRouteCircuitName" yaml:"expressRouteCircuitName"`
	// The type of the ExpressRoute Circuit Peering.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/express_route_circuit_peering#peering_type ExpressRouteCircuitPeering#peering_type}
	PeeringType *string `field:"required" json:"peeringType" yaml:"peeringType"`
	// The name of the resource group in which to create the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/express_route_circuit_peering#resource_group_name ExpressRouteCircuitPeering#resource_group_name}
	ResourceGroupName *string `field:"required" json:"resourceGroupName" yaml:"resourceGroupName"`
	// A valid VLAN ID to establish this peering on.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/express_route_circuit_peering#vlan_id ExpressRouteCircuitPeering#vlan_id}
	VlanId *float64 `field:"required" json:"vlanId" yaml:"vlanId"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/express_route_circuit_peering#id ExpressRouteCircuitPeering#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// A boolean value indicating whether the IPv4 peering is enabled.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/express_route_circuit_peering#ipv4_enabled ExpressRouteCircuitPeering#ipv4_enabled}
	Ipv4Enabled interface{} `field:"optional" json:"ipv4Enabled" yaml:"ipv4Enabled"`
	// ipv6 block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/express_route_circuit_peering#ipv6 ExpressRouteCircuitPeering#ipv6}
	Ipv6 *ExpressRouteCircuitPeeringIpv6 `field:"optional" json:"ipv6" yaml:"ipv6"`
	// microsoft_peering_config block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/express_route_circuit_peering#microsoft_peering_config ExpressRouteCircuitPeering#microsoft_peering_config}
	MicrosoftPeeringConfig *ExpressRouteCircuitPeeringMicrosoftPeeringConfig `field:"optional" json:"microsoftPeeringConfig" yaml:"microsoftPeeringConfig"`
	// Either a 16-bit or a 32-bit ASN. Can either be public or private.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/express_route_circuit_peering#peer_asn ExpressRouteCircuitPeering#peer_asn}
	PeerAsn *float64 `field:"optional" json:"peerAsn" yaml:"peerAsn"`
	// A `/30` subnet for the primary link.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/express_route_circuit_peering#primary_peer_address_prefix ExpressRouteCircuitPeering#primary_peer_address_prefix}
	PrimaryPeerAddressPrefix *string `field:"optional" json:"primaryPeerAddressPrefix" yaml:"primaryPeerAddressPrefix"`
	// The ID of the Route Filter. Only available when `peering_type` is set to `MicrosoftPeering`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/express_route_circuit_peering#route_filter_id ExpressRouteCircuitPeering#route_filter_id}
	RouteFilterId *string `field:"optional" json:"routeFilterId" yaml:"routeFilterId"`
	// A `/30` subnet for the secondary link.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/express_route_circuit_peering#secondary_peer_address_prefix ExpressRouteCircuitPeering#secondary_peer_address_prefix}
	SecondaryPeerAddressPrefix *string `field:"optional" json:"secondaryPeerAddressPrefix" yaml:"secondaryPeerAddressPrefix"`
	// The shared key.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/express_route_circuit_peering#shared_key ExpressRouteCircuitPeering#shared_key}
	SharedKey *string `field:"optional" json:"sharedKey" yaml:"sharedKey"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/express_route_circuit_peering#timeouts ExpressRouteCircuitPeering#timeouts}
	Timeouts *ExpressRouteCircuitPeeringTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
}

