// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package backuppolicyvm


type BackupPolicyVmRetentionYearly struct {
	// The number of yearly backups to keep.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/backup_policy_vm#count BackupPolicyVm#count}
	Count *float64 `field:"required" json:"count" yaml:"count"`
	// The months of the year to retain backups of.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/backup_policy_vm#months BackupPolicyVm#months}
	Months *[]*string `field:"required" json:"months" yaml:"months"`
	// The days of the month to retain backups of.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/backup_policy_vm#days BackupPolicyVm#days}
	Days *[]*float64 `field:"optional" json:"days" yaml:"days"`
	// Including the last day of the month.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/backup_policy_vm#include_last_days BackupPolicyVm#include_last_days}
	IncludeLastDays interface{} `field:"optional" json:"includeLastDays" yaml:"includeLastDays"`
	// The weekday backups to retain.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/backup_policy_vm#weekdays BackupPolicyVm#weekdays}
	Weekdays *[]*string `field:"optional" json:"weekdays" yaml:"weekdays"`
	// The weeks of the month to retain backups of.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/backup_policy_vm#weeks BackupPolicyVm#weeks}
	Weeks *[]*string `field:"optional" json:"weeks" yaml:"weeks"`
}

