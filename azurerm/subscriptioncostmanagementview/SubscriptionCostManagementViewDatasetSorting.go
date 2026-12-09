// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package subscriptioncostmanagementview


type SubscriptionCostManagementViewDatasetSorting struct {
	// Direction of sort.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/subscription_cost_management_view#direction SubscriptionCostManagementView#direction}
	Direction *string `field:"required" json:"direction" yaml:"direction"`
	// The name of the column to sort.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/subscription_cost_management_view#name SubscriptionCostManagementView#name}
	Name *string `field:"required" json:"name" yaml:"name"`
}

