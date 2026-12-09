// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package expressrouteconnection

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type ExpressRouteConnectionConfig struct {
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
	// The ID of the Express Route Circuit Peering that this Express Route Connection connects with.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/express_route_connection#express_route_circuit_peering_id ExpressRouteConnection#express_route_circuit_peering_id}
	ExpressRouteCircuitPeeringId *string `field:"required" json:"expressRouteCircuitPeeringId" yaml:"expressRouteCircuitPeeringId"`
	// The ID of the Express Route Gateway that this Express Route Connection connects with.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/express_route_connection#express_route_gateway_id ExpressRouteConnection#express_route_gateway_id}
	ExpressRouteGatewayId *string `field:"required" json:"expressRouteGatewayId" yaml:"expressRouteGatewayId"`
	// The name which should be used for this Express Route Connection.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/express_route_connection#name ExpressRouteConnection#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The authorization key to establish the Express Route Connection.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/express_route_connection#authorization_key ExpressRouteConnection#authorization_key}
	AuthorizationKey *string `field:"optional" json:"authorizationKey" yaml:"authorizationKey"`
	// Specified whether Fast Path is enabled for Virtual Wan Firewall Hub.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/express_route_connection#express_route_gateway_bypass_enabled ExpressRouteConnection#express_route_gateway_bypass_enabled}
	ExpressRouteGatewayBypassEnabled interface{} `field:"optional" json:"expressRouteGatewayBypassEnabled" yaml:"expressRouteGatewayBypassEnabled"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/express_route_connection#id ExpressRouteConnection#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// Whether Internet security is enabled for this Express Route Connection.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/express_route_connection#internet_security_enabled ExpressRouteConnection#internet_security_enabled}
	InternetSecurityEnabled interface{} `field:"optional" json:"internetSecurityEnabled" yaml:"internetSecurityEnabled"`
	// routing block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/express_route_connection#routing ExpressRouteConnection#routing}
	Routing *ExpressRouteConnectionRouting `field:"optional" json:"routing" yaml:"routing"`
	// The routing weight associated to the Express Route Connection.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/express_route_connection#routing_weight ExpressRouteConnection#routing_weight}
	RoutingWeight *float64 `field:"optional" json:"routingWeight" yaml:"routingWeight"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/express_route_connection#timeouts ExpressRouteConnection#timeouts}
	Timeouts *ExpressRouteConnectionTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
}

