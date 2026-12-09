// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package billingaccountcostmanagementexport


type BillingAccountCostManagementExportExportDataStorageLocation struct {
	// The Resource Manager ID of the container where exports will be uploaded.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/billing_account_cost_management_export#container_id BillingAccountCostManagementExport#container_id}
	ContainerId *string `field:"required" json:"containerId" yaml:"containerId"`
	// The path of the directory where exports will be uploaded.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/billing_account_cost_management_export#root_folder_path BillingAccountCostManagementExport#root_folder_path}
	RootFolderPath *string `field:"required" json:"rootFolderPath" yaml:"rootFolderPath"`
}

