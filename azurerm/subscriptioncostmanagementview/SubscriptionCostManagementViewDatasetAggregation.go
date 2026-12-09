// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package subscriptioncostmanagementview


type SubscriptionCostManagementViewDatasetAggregation struct {
	// The name of the column to aggregate.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/subscription_cost_management_view#column_name SubscriptionCostManagementView#column_name}
	ColumnName *string `field:"required" json:"columnName" yaml:"columnName"`
	// The name which should be used for this aggregation.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/subscription_cost_management_view#name SubscriptionCostManagementView#name}
	Name *string `field:"required" json:"name" yaml:"name"`
}

