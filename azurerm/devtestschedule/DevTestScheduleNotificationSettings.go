// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package devtestschedule


type DevTestScheduleNotificationSettings struct {
	// The status of the notification.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dev_test_schedule#status DevTestSchedule#status}
	Status *string `field:"optional" json:"status" yaml:"status"`
	// Time in minutes before event at which notification will be sent.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dev_test_schedule#time_in_minutes DevTestSchedule#time_in_minutes}
	TimeInMinutes *float64 `field:"optional" json:"timeInMinutes" yaml:"timeInMinutes"`
	// The webhook URL to which the notification will be sent.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dev_test_schedule#webhook_url DevTestSchedule#webhook_url}
	WebhookUrl *string `field:"optional" json:"webhookUrl" yaml:"webhookUrl"`
}

