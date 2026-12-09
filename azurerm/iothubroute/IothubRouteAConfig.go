// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package iothubroute

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type IothubRouteAConfig struct {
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
	// Whether a route is enabled.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iothub_route#enabled IothubRouteA#enabled}
	Enabled interface{} `field:"required" json:"enabled" yaml:"enabled"`
	// The list of endpoints to which messages that satisfy the condition are routed. Currently only one endpoint is allowed.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iothub_route#endpoint_names IothubRouteA#endpoint_names}
	EndpointNames *[]*string `field:"required" json:"endpointNames" yaml:"endpointNames"`
	// The name of the IoTHub to which this Route belongs.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iothub_route#iothub_name IothubRouteA#iothub_name}
	IothubName *string `field:"required" json:"iothubName" yaml:"iothubName"`
	// The name of the route.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iothub_route#name IothubRouteA#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The name of the resource group in which to create the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iothub_route#resource_group_name IothubRouteA#resource_group_name}
	ResourceGroupName *string `field:"required" json:"resourceGroupName" yaml:"resourceGroupName"`
	// The source that the routing rule is to be applied to.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iothub_route#source IothubRouteA#source}
	Source *string `field:"required" json:"source" yaml:"source"`
	// The condition that is evaluated to apply the routing rule. For grammar, see: <https://learn.microsoft.com/azure/iot-hub/iot-hub-devguide-query-language>.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iothub_route#condition IothubRouteA#condition}
	Condition *string `field:"optional" json:"condition" yaml:"condition"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iothub_route#id IothubRouteA#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iothub_route#timeouts IothubRouteA#timeouts}
	Timeouts *IothubRouteTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
}

