// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package backuppolicyvmworkload


type BackupPolicyVmWorkloadProtectionPolicyRetentionWeekly struct {
	// The number of weekly backups to keep.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/backup_policy_vm_workload#count BackupPolicyVmWorkload#count}
	Count *float64 `field:"required" json:"count" yaml:"count"`
	// The weekday backups to retain.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/backup_policy_vm_workload#weekdays BackupPolicyVmWorkload#weekdays}
	Weekdays *[]*string `field:"required" json:"weekdays" yaml:"weekdays"`
}

