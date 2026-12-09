// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package oracleautonomousdatabase


type OracleAutonomousDatabaseLongTermBackupSchedule struct {
	// A boolean value that indicates whether the long term backup schedule is enabled.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/oracle_autonomous_database#enabled OracleAutonomousDatabase#enabled}
	Enabled interface{} `field:"required" json:"enabled" yaml:"enabled"`
	// The schedule for automated long-term backups.
	//
	// For example, if the Backup date and Time is `Jan 24, 2025 00:09:00 UTC` and this is a Tuesday, and Weekly is selected, the long-term backup will happen every Tuesday.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/oracle_autonomous_database#repeat_cadence OracleAutonomousDatabase#repeat_cadence}
	RepeatCadence *string `field:"required" json:"repeatCadence" yaml:"repeatCadence"`
	// The retention period in days for the Autonomous Database Backup.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/oracle_autonomous_database#retention_period_in_days OracleAutonomousDatabase#retention_period_in_days}
	RetentionPeriodInDays *float64 `field:"required" json:"retentionPeriodInDays" yaml:"retentionPeriodInDays"`
	// The date and time in which the backup should be taken in ISO8601 Date Time format.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/oracle_autonomous_database#time_of_backup OracleAutonomousDatabase#time_of_backup}
	TimeOfBackup *string `field:"required" json:"timeOfBackup" yaml:"timeOfBackup"`
}

