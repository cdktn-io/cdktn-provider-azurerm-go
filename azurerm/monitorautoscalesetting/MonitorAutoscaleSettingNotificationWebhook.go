// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package monitorautoscalesetting


type MonitorAutoscaleSettingNotificationWebhook struct {
	// The HTTPS URI which should receive scale notifications.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_autoscale_setting#service_uri MonitorAutoscaleSetting#service_uri}
	ServiceUri *string `field:"required" json:"serviceUri" yaml:"serviceUri"`
	// A map of settings.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_autoscale_setting#properties MonitorAutoscaleSetting#properties}
	Properties *map[string]*string `field:"optional" json:"properties" yaml:"properties"`
}

