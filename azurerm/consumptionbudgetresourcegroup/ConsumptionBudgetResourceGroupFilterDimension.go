// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package consumptionbudgetresourcegroup


type ConsumptionBudgetResourceGroupFilterDimension struct {
	// The name of the column to use for the filter.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/consumption_budget_resource_group#name ConsumptionBudgetResourceGroup#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// A list of values for the column.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/consumption_budget_resource_group#values ConsumptionBudgetResourceGroup#values}
	Values *[]*string `field:"required" json:"values" yaml:"values"`
	// The operator to use for comparison.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/consumption_budget_resource_group#operator ConsumptionBudgetResourceGroup#operator}
	Operator *string `field:"optional" json:"operator" yaml:"operator"`
}

