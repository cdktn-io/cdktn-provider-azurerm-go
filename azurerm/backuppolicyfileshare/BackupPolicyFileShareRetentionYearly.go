// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package backuppolicyfileshare


type BackupPolicyFileShareRetentionYearly struct {
	// The number of yearly backups to keep.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/backup_policy_file_share#count BackupPolicyFileShare#count}
	Count *float64 `field:"required" json:"count" yaml:"count"`
	// The months of the year to retain backups of.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/backup_policy_file_share#months BackupPolicyFileShare#months}
	Months *[]*string `field:"required" json:"months" yaml:"months"`
	// The days of the month to retain backups of.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/backup_policy_file_share#days BackupPolicyFileShare#days}
	Days *[]*float64 `field:"optional" json:"days" yaml:"days"`
	// Including the last day of the month.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/backup_policy_file_share#include_last_days BackupPolicyFileShare#include_last_days}
	IncludeLastDays interface{} `field:"optional" json:"includeLastDays" yaml:"includeLastDays"`
	// The weekday backups to retain.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/backup_policy_file_share#weekdays BackupPolicyFileShare#weekdays}
	Weekdays *[]*string `field:"optional" json:"weekdays" yaml:"weekdays"`
	// The weeks of the month to retain backups of.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/backup_policy_file_share#weeks BackupPolicyFileShare#weeks}
	Weeks *[]*string `field:"optional" json:"weeks" yaml:"weeks"`
}

