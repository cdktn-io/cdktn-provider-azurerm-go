// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package monitormetricalert


type MonitorMetricAlertApplicationInsightsWebTestLocationAvailabilityCriteria struct {
	// The ID of the Application Insights Resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_metric_alert#component_id MonitorMetricAlert#component_id}
	ComponentId *string `field:"required" json:"componentId" yaml:"componentId"`
	// The number of failed locations.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_metric_alert#failed_location_count MonitorMetricAlert#failed_location_count}
	FailedLocationCount *float64 `field:"required" json:"failedLocationCount" yaml:"failedLocationCount"`
	// The ID of the Application Insights Web Test.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_metric_alert#web_test_id MonitorMetricAlert#web_test_id}
	WebTestId *string `field:"required" json:"webTestId" yaml:"webTestId"`
}

