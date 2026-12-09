// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package billingaccountcostmanagementexport


type BillingAccountCostManagementExportExportDataOptions struct {
	// The time frame for pulling date for the query. If custom, then a specific time period must be provided.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/billing_account_cost_management_export#time_frame BillingAccountCostManagementExport#time_frame}
	TimeFrame *string `field:"required" json:"timeFrame" yaml:"timeFrame"`
	// The type of the query.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/billing_account_cost_management_export#type BillingAccountCostManagementExport#type}
	Type *string `field:"required" json:"type" yaml:"type"`
}

