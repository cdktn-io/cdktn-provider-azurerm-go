// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package backuppolicyfileshare


type BackupPolicyFileShareBackup struct {
	// Sets the backup frequency.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/backup_policy_file_share#frequency BackupPolicyFileShare#frequency}
	Frequency *string `field:"required" json:"frequency" yaml:"frequency"`
	// hourly block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/backup_policy_file_share#hourly BackupPolicyFileShare#hourly}
	Hourly *BackupPolicyFileShareBackupHourly `field:"optional" json:"hourly" yaml:"hourly"`
	// The time of day to perform the backup in 24-hour format.
	//
	// Times must be either on the hour or half hour (e.g. 12:00, 12:30, 13:00, etc.).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/backup_policy_file_share#time BackupPolicyFileShare#time}
	Time *string `field:"optional" json:"time" yaml:"time"`
}

