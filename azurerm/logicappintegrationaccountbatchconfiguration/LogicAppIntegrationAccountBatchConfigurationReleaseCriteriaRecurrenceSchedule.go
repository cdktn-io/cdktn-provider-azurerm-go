// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package logicappintegrationaccountbatchconfiguration


type LogicAppIntegrationAccountBatchConfigurationReleaseCriteriaRecurrenceSchedule struct {
	// A list containing a single item, which specifies the Hour interval at which this recurrence should be triggered.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/logic_app_integration_account_batch_configuration#hours LogicAppIntegrationAccountBatchConfiguration#hours}
	Hours *[]*float64 `field:"optional" json:"hours" yaml:"hours"`
	// A list containing a single item which specifies the Minute interval at which this recurrence should be triggered.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/logic_app_integration_account_batch_configuration#minutes LogicAppIntegrationAccountBatchConfiguration#minutes}
	Minutes *[]*float64 `field:"optional" json:"minutes" yaml:"minutes"`
	// A list of days of the month that the job should execute on.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/logic_app_integration_account_batch_configuration#month_days LogicAppIntegrationAccountBatchConfiguration#month_days}
	MonthDays *[]*float64 `field:"optional" json:"monthDays" yaml:"monthDays"`
	// monthly block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/logic_app_integration_account_batch_configuration#monthly LogicAppIntegrationAccountBatchConfiguration#monthly}
	Monthly interface{} `field:"optional" json:"monthly" yaml:"monthly"`
	// A list of days of the week that the job should execute on.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/logic_app_integration_account_batch_configuration#week_days LogicAppIntegrationAccountBatchConfiguration#week_days}
	WeekDays *[]*string `field:"optional" json:"weekDays" yaml:"weekDays"`
}

