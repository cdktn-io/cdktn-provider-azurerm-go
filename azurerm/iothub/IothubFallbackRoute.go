// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package iothub


type IothubFallbackRoute struct {
	// The condition that is evaluated to apply the routing rule. For grammar, see: <https://learn.microsoft.com/azure/iot-hub/iot-hub-devguide-query-language>.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iothub#condition Iothub#condition}
	Condition *string `field:"optional" json:"condition" yaml:"condition"`
	// Used to specify whether the fallback route is enabled.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iothub#enabled Iothub#enabled}
	Enabled interface{} `field:"optional" json:"enabled" yaml:"enabled"`
	// The endpoints to which messages that satisfy the condition are routed. Currently only 1 endpoint is allowed.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iothub#endpoint_names Iothub#endpoint_names}
	EndpointNames *[]*string `field:"optional" json:"endpointNames" yaml:"endpointNames"`
	// The source that the routing rule is to be applied to, such as `DeviceMessages`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iothub#source Iothub#source}
	Source *string `field:"optional" json:"source" yaml:"source"`
}

