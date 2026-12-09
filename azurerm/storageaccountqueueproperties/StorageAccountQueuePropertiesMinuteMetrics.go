// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package storageaccountqueueproperties


type StorageAccountQueuePropertiesMinuteMetrics struct {
	// The version of storage analytics to configure.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_account_queue_properties#version StorageAccountQueueProperties#version}
	Version *string `field:"required" json:"version" yaml:"version"`
	// Whether metrics should generate summary statistics for called API operations.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_account_queue_properties#include_apis StorageAccountQueueProperties#include_apis}
	IncludeApis interface{} `field:"optional" json:"includeApis" yaml:"includeApis"`
	// The number of days that logs will be retained.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_account_queue_properties#retention_policy_days StorageAccountQueueProperties#retention_policy_days}
	RetentionPolicyDays *float64 `field:"optional" json:"retentionPolicyDays" yaml:"retentionPolicyDays"`
}

