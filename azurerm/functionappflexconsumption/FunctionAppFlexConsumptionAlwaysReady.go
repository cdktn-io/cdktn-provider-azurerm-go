// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package functionappflexconsumption


type FunctionAppFlexConsumptionAlwaysReady struct {
	// The name of the `always_ready` of the Function App.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/function_app_flex_consumption#name FunctionAppFlexConsumption#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The instance count of the `always_ready` of the Function App.
	//
	// The minimum number is `0`. The total number of `instance_count` should not exceed the `maximum_instance_count`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/function_app_flex_consumption#instance_count FunctionAppFlexConsumption#instance_count}
	InstanceCount *float64 `field:"optional" json:"instanceCount" yaml:"instanceCount"`
}

