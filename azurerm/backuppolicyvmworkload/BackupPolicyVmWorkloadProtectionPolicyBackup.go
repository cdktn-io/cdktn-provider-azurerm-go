// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package backuppolicyvmworkload


type BackupPolicyVmWorkloadProtectionPolicyBackup struct {
	// The backup frequency for the VM Workload Backup Policy.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/backup_policy_vm_workload#frequency BackupPolicyVmWorkload#frequency}
	Frequency *string `field:"optional" json:"frequency" yaml:"frequency"`
	// The backup frequency in minutes for the VM Workload Backup Policy.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/backup_policy_vm_workload#frequency_in_minutes BackupPolicyVmWorkload#frequency_in_minutes}
	FrequencyInMinutes *float64 `field:"optional" json:"frequencyInMinutes" yaml:"frequencyInMinutes"`
	// The time of day to perform the backup in 24hour format.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/backup_policy_vm_workload#time BackupPolicyVmWorkload#time}
	Time *string `field:"optional" json:"time" yaml:"time"`
	// The days of the week to perform backups on. This is used when `frequency` is `Weekly`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/backup_policy_vm_workload#weekdays BackupPolicyVmWorkload#weekdays}
	Weekdays *[]*string `field:"optional" json:"weekdays" yaml:"weekdays"`
}

