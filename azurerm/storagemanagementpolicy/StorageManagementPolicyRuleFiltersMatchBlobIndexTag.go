// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package storagemanagementpolicy


type StorageManagementPolicyRuleFiltersMatchBlobIndexTag struct {
	// The filter tag name used for tag based filtering for blob objects.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_management_policy#name StorageManagementPolicy#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The filter tag value used for tag based filtering for blob objects.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_management_policy#value StorageManagementPolicy#value}
	Value *string `field:"required" json:"value" yaml:"value"`
	// The comparison operator which is used for object comparison and filtering.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_management_policy#operation StorageManagementPolicy#operation}
	Operation *string `field:"optional" json:"operation" yaml:"operation"`
}

