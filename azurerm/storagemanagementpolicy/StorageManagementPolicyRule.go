// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package storagemanagementpolicy


type StorageManagementPolicyRule struct {
	// actions block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_management_policy#actions StorageManagementPolicy#actions}
	Actions *StorageManagementPolicyRuleActions `field:"required" json:"actions" yaml:"actions"`
	// Boolean to specify whether the rule is enabled.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_management_policy#enabled StorageManagementPolicy#enabled}
	Enabled interface{} `field:"required" json:"enabled" yaml:"enabled"`
	// filters block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_management_policy#filters StorageManagementPolicy#filters}
	Filters *StorageManagementPolicyRuleFilters `field:"required" json:"filters" yaml:"filters"`
	// The name of the rule. Rule name is case-sensitive.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_management_policy#name StorageManagementPolicy#name}
	Name *string `field:"required" json:"name" yaml:"name"`
}

