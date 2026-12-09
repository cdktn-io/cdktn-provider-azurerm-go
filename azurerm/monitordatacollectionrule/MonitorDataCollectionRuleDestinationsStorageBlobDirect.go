// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package monitordatacollectionrule


type MonitorDataCollectionRuleDestinationsStorageBlobDirect struct {
	// The Storage Container name.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_data_collection_rule#container_name MonitorDataCollectionRule#container_name}
	ContainerName *string `field:"required" json:"containerName" yaml:"containerName"`
	// The name which should be used for this destination.
	//
	// This name should be unique across all destinations regardless of type within the Data Collection Rule.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_data_collection_rule#name MonitorDataCollectionRule#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The resource ID of the Storage Account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_data_collection_rule#storage_account_id MonitorDataCollectionRule#storage_account_id}
	StorageAccountId *string `field:"required" json:"storageAccountId" yaml:"storageAccountId"`
}

