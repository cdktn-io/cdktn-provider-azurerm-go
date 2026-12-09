// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package machinelearningregistry


type MachineLearningRegistryReplicationRegion struct {
	// The Azure Region in which to provision the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/machine_learning_registry#location MachineLearningRegistry#location}
	Location *string `field:"required" json:"location" yaml:"location"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/machine_learning_registry#system_created_storage_account_hierarchical_namespace_enabled MachineLearningRegistry#system_created_storage_account_hierarchical_namespace_enabled}.
	SystemCreatedStorageAccountHierarchicalNamespaceEnabled interface{} `field:"optional" json:"systemCreatedStorageAccountHierarchicalNamespaceEnabled" yaml:"systemCreatedStorageAccountHierarchicalNamespaceEnabled"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/machine_learning_registry#system_created_storage_account_type MachineLearningRegistry#system_created_storage_account_type}.
	SystemCreatedStorageAccountType *string `field:"optional" json:"systemCreatedStorageAccountType" yaml:"systemCreatedStorageAccountType"`
}

