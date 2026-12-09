// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package backuppolicyfileshare


type BackupPolicyFileShareBackupHourly struct {
	// The interval at which backup needs to be triggered.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/backup_policy_file_share#interval BackupPolicyFileShare#interval}
	Interval *float64 `field:"required" json:"interval" yaml:"interval"`
	// The start time of the hourly backup.
	//
	// The time format should be in 24-hour format. Times must be either on the hour or half hour (e.g. 12:00, 12:30, 13:00, etc.).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/backup_policy_file_share#start_time BackupPolicyFileShare#start_time}
	StartTime *string `field:"required" json:"startTime" yaml:"startTime"`
	// The duration of the backup window in hours. Details could be found [here](https://learn.microsoft.com/azure/backup/backup-azure-files-faq#what-does-the-duration-attribute-in-azure-files-backup-policy-signify-).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/backup_policy_file_share#window_duration BackupPolicyFileShare#window_duration}
	WindowDuration *float64 `field:"required" json:"windowDuration" yaml:"windowDuration"`
}

