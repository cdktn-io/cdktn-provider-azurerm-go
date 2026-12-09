// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package routeserverbgpconnection

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type RouteServerBgpConnectionConfig struct {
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
	// The name which should be used for this Route Server BGP Connection.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/route_server_bgp_connection#name RouteServerBgpConnection#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The peer autonomous system number for the Route Server BGP Connection.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/route_server_bgp_connection#peer_asn RouteServerBgpConnection#peer_asn}
	PeerAsn *float64 `field:"required" json:"peerAsn" yaml:"peerAsn"`
	// The peer IP address for the Route Server BGP Connection.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/route_server_bgp_connection#peer_ip RouteServerBgpConnection#peer_ip}
	PeerIp *string `field:"required" json:"peerIp" yaml:"peerIp"`
	// The ID of the Route Server within which this BGP connection should be created.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/route_server_bgp_connection#route_server_id RouteServerBgpConnection#route_server_id}
	RouteServerId *string `field:"required" json:"routeServerId" yaml:"routeServerId"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/route_server_bgp_connection#id RouteServerBgpConnection#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/route_server_bgp_connection#timeouts RouteServerBgpConnection#timeouts}
	Timeouts *RouteServerBgpConnectionTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
}

