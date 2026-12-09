// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package resourcegroupcostmanagementview


type ResourceGroupCostManagementViewDatasetGrouping struct {
	// The name of the column to group.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/resource_group_cost_management_view#name ResourceGroupCostManagementView#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The type of column.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/resource_group_cost_management_view#type ResourceGroupCostManagementView#type}
	Type *string `field:"required" json:"type" yaml:"type"`
}

