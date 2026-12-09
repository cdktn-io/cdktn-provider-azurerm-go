// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package automanageconfiguration


type AutomanageConfigurationBackupSchedulePolicy struct {
	// The schedule policy type of the backup policy.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/automanage_configuration#schedule_policy_type AutomanageConfiguration#schedule_policy_type}
	SchedulePolicyType *string `field:"optional" json:"schedulePolicyType" yaml:"schedulePolicyType"`
	// The schedule run days of the backup policy.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/automanage_configuration#schedule_run_days AutomanageConfiguration#schedule_run_days}
	ScheduleRunDays *[]*string `field:"optional" json:"scheduleRunDays" yaml:"scheduleRunDays"`
	// The schedule run frequency of the backup policy.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/automanage_configuration#schedule_run_frequency AutomanageConfiguration#schedule_run_frequency}
	ScheduleRunFrequency *string `field:"optional" json:"scheduleRunFrequency" yaml:"scheduleRunFrequency"`
	// The schedule run times of the backup policy.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/automanage_configuration#schedule_run_times AutomanageConfiguration#schedule_run_times}
	ScheduleRunTimes *[]*string `field:"optional" json:"scheduleRunTimes" yaml:"scheduleRunTimes"`
}

