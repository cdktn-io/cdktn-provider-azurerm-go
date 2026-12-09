// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package storageaccounttableproperties


type StorageAccountTablePropertiesLogging struct {
	// Whether all delete requests should be logged.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_account_table_properties#delete StorageAccountTableProperties#delete}
	Delete interface{} `field:"required" json:"delete" yaml:"delete"`
	// Whether all read requests should be logged.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_account_table_properties#read StorageAccountTableProperties#read}
	Read interface{} `field:"required" json:"read" yaml:"read"`
	// The version of storage analytics to configure.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_account_table_properties#version StorageAccountTableProperties#version}
	Version *string `field:"required" json:"version" yaml:"version"`
	// Whether all write requests should be logged.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_account_table_properties#write StorageAccountTableProperties#write}
	Write interface{} `field:"required" json:"write" yaml:"write"`
	// The number of days that logs will be retained.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_account_table_properties#retention_policy_days StorageAccountTableProperties#retention_policy_days}
	RetentionPolicyDays *float64 `field:"optional" json:"retentionPolicyDays" yaml:"retentionPolicyDays"`
}

