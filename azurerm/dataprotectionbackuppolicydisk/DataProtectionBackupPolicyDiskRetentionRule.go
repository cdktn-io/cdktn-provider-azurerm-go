// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package dataprotectionbackuppolicydisk


type DataProtectionBackupPolicyDiskRetentionRule struct {
	// criteria block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/data_protection_backup_policy_disk#criteria DataProtectionBackupPolicyDisk#criteria}
	Criteria *DataProtectionBackupPolicyDiskRetentionRuleCriteria `field:"required" json:"criteria" yaml:"criteria"`
	// Duration of deletion after given timespan. It should follow `ISO 8601` duration format.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/data_protection_backup_policy_disk#duration DataProtectionBackupPolicyDisk#duration}
	Duration *string `field:"required" json:"duration" yaml:"duration"`
	// The name which should be used for this retention rule.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/data_protection_backup_policy_disk#name DataProtectionBackupPolicyDisk#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// Retention Tag priority.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/data_protection_backup_policy_disk#priority DataProtectionBackupPolicyDisk#priority}
	Priority *float64 `field:"required" json:"priority" yaml:"priority"`
}

