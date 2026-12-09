// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package costmanagementscheduledaction

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type CostManagementScheduledActionConfig struct {
	// Experimental.
	Connection interface{} `field:"optional" json:"connection" yaml:"connection"`
	// Experimental.
	Count interface{} `field:"optional" json:"count" yaml:"count"`
	// Experimental.
	DependsOn *[]cdktn.ITerraformDependable `field:"optional" json:"dependsOn" yaml:"dependsOn"`
	// Experimental.
	ForEach cdktn.ITerraformIterator `field:"optional" json:"forEach" yaml:"forEach"`
	// Experimental.
	Lifecycle *cdktn.TerraformResourceLifecycle `field:"optional" json:"lifecycle" yaml:"lifecycle"`
	// Experimental.
	Provider cdktn.TerraformProvider `field:"optional" json:"provider" yaml:"provider"`
	// Experimental.
	Provisioners *[]interface{} `field:"optional" json:"provisioners" yaml:"provisioners"`
	// User visible input name of the Cost Management Scheduled Action.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cost_management_scheduled_action#display_name CostManagementScheduledAction#display_name}
	DisplayName *string `field:"required" json:"displayName" yaml:"displayName"`
	// A list of email addresses that will receive the Scheduled Action.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cost_management_scheduled_action#email_addresses CostManagementScheduledAction#email_addresses}
	EmailAddresses *[]*string `field:"required" json:"emailAddresses" yaml:"emailAddresses"`
	// Subject of the email.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cost_management_scheduled_action#email_subject CostManagementScheduledAction#email_subject}
	EmailSubject *string `field:"required" json:"emailSubject" yaml:"emailSubject"`
	// The end date and time of the Scheduled Action (UTC).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cost_management_scheduled_action#end_date CostManagementScheduledAction#end_date}
	EndDate *string `field:"required" json:"endDate" yaml:"endDate"`
	// Frequency of the schedule.
	//
	// Value `Monthly` requires either `weeks_of_month` and `days_of_week` or `day_of_month` to be specified. Value `Weekly` requires `days_of_week` to be specified.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cost_management_scheduled_action#frequency CostManagementScheduledAction#frequency}
	Frequency *string `field:"required" json:"frequency" yaml:"frequency"`
	// The name which should be used for this Azure Cost Management Scheduled Action.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cost_management_scheduled_action#name CostManagementScheduledAction#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The start date and time of the Scheduled Action (UTC).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cost_management_scheduled_action#start_date CostManagementScheduledAction#start_date}
	StartDate *string `field:"required" json:"startDate" yaml:"startDate"`
	// The ID of the Cost Management View that is used by the Scheduled Action.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cost_management_scheduled_action#view_id CostManagementScheduledAction#view_id}
	ViewId *string `field:"required" json:"viewId" yaml:"viewId"`
	// UTC day on which cost analysis data will be emailed. This property is applicable when `frequency` is `Monthly`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cost_management_scheduled_action#day_of_month CostManagementScheduledAction#day_of_month}
	DayOfMonth *float64 `field:"optional" json:"dayOfMonth" yaml:"dayOfMonth"`
	// A list of day names on which cost analysis data will be emailed.
	//
	// This property is applicable when frequency is `Weekly` or `Monthly`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cost_management_scheduled_action#days_of_week CostManagementScheduledAction#days_of_week}
	DaysOfWeek *[]*string `field:"optional" json:"daysOfWeek" yaml:"daysOfWeek"`
	// Email address of the point of contact that should get the unsubscribe requests of Scheduled Action notification emails.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cost_management_scheduled_action#email_address_sender CostManagementScheduledAction#email_address_sender}
	EmailAddressSender *string `field:"optional" json:"emailAddressSender" yaml:"emailAddressSender"`
	// UTC time at which cost analysis data will be emailed.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cost_management_scheduled_action#hour_of_day CostManagementScheduledAction#hour_of_day}
	HourOfDay *float64 `field:"optional" json:"hourOfDay" yaml:"hourOfDay"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cost_management_scheduled_action#id CostManagementScheduledAction#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// Message to be added in the email.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cost_management_scheduled_action#message CostManagementScheduledAction#message}
	Message *string `field:"optional" json:"message" yaml:"message"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cost_management_scheduled_action#timeouts CostManagementScheduledAction#timeouts}
	Timeouts *CostManagementScheduledActionTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
	// A list of weeks in which cost analysis data will be emailed.
	//
	// This property is applicable when `frequency` is `Monthly` and used in combination with `days_of_week`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cost_management_scheduled_action#weeks_of_month CostManagementScheduledAction#weeks_of_month}
	WeeksOfMonth *[]*string `field:"optional" json:"weeksOfMonth" yaml:"weeksOfMonth"`
}

