// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package devtestglobalvmshutdownschedule


type DevTestGlobalVmShutdownScheduleNotificationSettings struct {
	// Whether to enable pre-shutdown notifications.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dev_test_global_vm_shutdown_schedule#enabled DevTestGlobalVmShutdownSchedule#enabled}
	Enabled interface{} `field:"required" json:"enabled" yaml:"enabled"`
	// E-mail address to which the notification will be sent.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dev_test_global_vm_shutdown_schedule#email DevTestGlobalVmShutdownSchedule#email}
	Email *string `field:"optional" json:"email" yaml:"email"`
	// Time in minutes between 15 and 120 before a shutdown event at which a notification will be sent.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dev_test_global_vm_shutdown_schedule#time_in_minutes DevTestGlobalVmShutdownSchedule#time_in_minutes}
	TimeInMinutes *float64 `field:"optional" json:"timeInMinutes" yaml:"timeInMinutes"`
	// The webhook URL to which the notification will be sent.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dev_test_global_vm_shutdown_schedule#webhook_url DevTestGlobalVmShutdownSchedule#webhook_url}
	WebhookUrl *string `field:"optional" json:"webhookUrl" yaml:"webhookUrl"`
}

