// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package backuppolicyvm


type BackupPolicyVmBackup struct {
	// Sets the backup frequency.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/backup_policy_vm#frequency BackupPolicyVm#frequency}
	Frequency *string `field:"required" json:"frequency" yaml:"frequency"`
	// The time of day to perform the backup in 24hour format.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/backup_policy_vm#time BackupPolicyVm#time}
	Time *string `field:"required" json:"time" yaml:"time"`
	// Duration of the backup window in hours.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/backup_policy_vm#hour_duration BackupPolicyVm#hour_duration}
	HourDuration *float64 `field:"optional" json:"hourDuration" yaml:"hourDuration"`
	// Interval in hour at which backup is triggered. This is used when `frequency` is `Hourly`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/backup_policy_vm#hour_interval BackupPolicyVm#hour_interval}
	HourInterval *float64 `field:"optional" json:"hourInterval" yaml:"hourInterval"`
	// The days of the week to perform backups on. This is used when `frequency` is `Weekly`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/backup_policy_vm#weekdays BackupPolicyVm#weekdays}
	Weekdays *[]*string `field:"optional" json:"weekdays" yaml:"weekdays"`
}

