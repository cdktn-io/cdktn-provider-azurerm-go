// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package storageaccountqueueproperties


type StorageAccountQueuePropertiesLogging struct {
	// Whether all delete requests should be logged.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_account_queue_properties#delete StorageAccountQueueProperties#delete}
	Delete interface{} `field:"required" json:"delete" yaml:"delete"`
	// Whether all read requests should be logged.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_account_queue_properties#read StorageAccountQueueProperties#read}
	Read interface{} `field:"required" json:"read" yaml:"read"`
	// The version of storage analytics to configure.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_account_queue_properties#version StorageAccountQueueProperties#version}
	Version *string `field:"required" json:"version" yaml:"version"`
	// Whether all write requests should be logged.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_account_queue_properties#write StorageAccountQueueProperties#write}
	Write interface{} `field:"required" json:"write" yaml:"write"`
	// The number of days that logs will be retained.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_account_queue_properties#retention_policy_days StorageAccountQueueProperties#retention_policy_days}
	RetentionPolicyDays *float64 `field:"optional" json:"retentionPolicyDays" yaml:"retentionPolicyDays"`
}

