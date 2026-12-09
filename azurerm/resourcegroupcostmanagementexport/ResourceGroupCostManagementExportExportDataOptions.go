// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package resourcegroupcostmanagementexport


type ResourceGroupCostManagementExportExportDataOptions struct {
	// The time frame for pulling date for the query. If custom, then a specific time period must be provided.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/resource_group_cost_management_export#time_frame ResourceGroupCostManagementExport#time_frame}
	TimeFrame *string `field:"required" json:"timeFrame" yaml:"timeFrame"`
	// The type of the query.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/resource_group_cost_management_export#type ResourceGroupCostManagementExport#type}
	Type *string `field:"required" json:"type" yaml:"type"`
}

