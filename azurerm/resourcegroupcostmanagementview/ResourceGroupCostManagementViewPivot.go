// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package resourcegroupcostmanagementview


type ResourceGroupCostManagementViewPivot struct {
	// The name of the column which should be used for this sub-view in the Cost Analysis UI.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/resource_group_cost_management_view#name ResourceGroupCostManagementView#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The data type to show in this sub-view.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/resource_group_cost_management_view#type ResourceGroupCostManagementView#type}
	Type *string `field:"required" json:"type" yaml:"type"`
}

