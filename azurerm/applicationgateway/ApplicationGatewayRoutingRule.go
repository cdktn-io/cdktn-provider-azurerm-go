// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package applicationgateway


type ApplicationGatewayRoutingRule struct {
	// The Name of the Backend Address Pool which should be used for this Routing Rule.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#backend_address_pool_name ApplicationGateway#backend_address_pool_name}
	BackendAddressPoolName *string `field:"required" json:"backendAddressPoolName" yaml:"backendAddressPoolName"`
	// The Name of the Backend Settings which should be used for this Routing Rule.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#backend_name ApplicationGateway#backend_name}
	BackendName *string `field:"required" json:"backendName" yaml:"backendName"`
	// The Name of the Listener which should be used for this Routing Rule.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#listener_name ApplicationGateway#listener_name}
	ListenerName *string `field:"required" json:"listenerName" yaml:"listenerName"`
	// The Name of this Routing Rule.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#name ApplicationGateway#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The routing rule priority, indicating the order in which rules are evaluated.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#priority ApplicationGateway#priority}
	Priority *float64 `field:"required" json:"priority" yaml:"priority"`
}

