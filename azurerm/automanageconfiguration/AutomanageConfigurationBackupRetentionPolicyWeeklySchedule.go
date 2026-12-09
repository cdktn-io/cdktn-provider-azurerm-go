// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package automanageconfiguration


type AutomanageConfigurationBackupRetentionPolicyWeeklySchedule struct {
	// retention_duration block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/automanage_configuration#retention_duration AutomanageConfiguration#retention_duration}
	RetentionDuration *AutomanageConfigurationBackupRetentionPolicyWeeklyScheduleRetentionDuration `field:"optional" json:"retentionDuration" yaml:"retentionDuration"`
	// The retention times of the backup policy.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/automanage_configuration#retention_times AutomanageConfiguration#retention_times}
	RetentionTimes *[]*string `field:"optional" json:"retentionTimes" yaml:"retentionTimes"`
}

