// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package backuppolicyvmworkload


type BackupPolicyVmWorkloadProtectionPolicyRetentionYearly struct {
	// The number of yearly backups to keep.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/backup_policy_vm_workload#count BackupPolicyVmWorkload#count}
	Count *float64 `field:"required" json:"count" yaml:"count"`
	// The retention schedule format type for yearly retention policy.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/backup_policy_vm_workload#format_type BackupPolicyVmWorkload#format_type}
	FormatType *string `field:"required" json:"formatType" yaml:"formatType"`
	// The months of the year to retain backups of.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/backup_policy_vm_workload#months BackupPolicyVmWorkload#months}
	Months *[]*string `field:"required" json:"months" yaml:"months"`
	// The monthday backups to retain.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/backup_policy_vm_workload#monthdays BackupPolicyVmWorkload#monthdays}
	Monthdays *[]*float64 `field:"optional" json:"monthdays" yaml:"monthdays"`
	// The weekday backups to retain.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/backup_policy_vm_workload#weekdays BackupPolicyVmWorkload#weekdays}
	Weekdays *[]*string `field:"optional" json:"weekdays" yaml:"weekdays"`
	// The weeks of the month to retain backups of.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/backup_policy_vm_workload#weeks BackupPolicyVmWorkload#weeks}
	Weeks *[]*string `field:"optional" json:"weeks" yaml:"weeks"`
}

